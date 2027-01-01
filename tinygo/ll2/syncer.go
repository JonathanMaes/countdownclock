package ll2

import (
	"CountdownClock/util"
	"CountdownClock/web"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"
)

type LL2Sync struct {
	APIthrottle     int  // Perform at most this many API requests per hour
	KeepSeconds     int  // Launch will be displayed until at most T+<keep_seconds>
	Dev             bool // Whether to use lldev or ll, for testing purposes.
	LastRequestTime int64
	thresholds      Threshold // Seconds until launch (<0 is T+) when we will re-fetch data (to detect HOLD HOLD HOLD)
	t_min           int64     // Earliest time when we want to know a launch (used in get_upcoming)
	Launches        []Launch
}

// Get it? Dev-ault? 🤣
func NewLL2SyncDevault() LL2Sync {
	return NewLL2Sync(15, 3600, true)
}

func NewLL2SyncDefault() LL2Sync {
	return NewLL2Sync(15, 3600, false)
}

func NewLL2Sync(API_throttle, keep_seconds int, dev bool) LL2Sync {
	return LL2Sync{
		APIthrottle: API_throttle,
		KeepSeconds: keep_seconds,
		Dev:         dev,
		thresholds:  NewThreshold([]int64{180, 60, -60, -180}, 0),
	}
}

// Earliest time when we want to know a launch (used in get_upcoming)
func (ll *LL2Sync) Tmin() int64 {
	now := time.Now().Unix()
	ll.t_min = max(ll.t_min, now-int64(ll.KeepSeconds)) // At most KeepSeconds ago
	if len(ll.Launches) >= 2 {                          // Check if launch 1 is closer than launch 0
		dt_last := now - ll.Launches[0].NETepoch.Value // Seconds since launch 0
		dt_next := ll.Launches[1].NETepoch.Value - now // Seconds until launch 1
		if dt_next < dt_last {
			ll.t_min = ll.Launches[0].NETepoch.Value + 1
		}
	}
	return ll.t_min
}

// A good interval between two API requests, taking into
// account the API throttling and one launch per hour,
// plus some headroom in case there would be multiple.
//
// Two launches within 1 hour only happened twice in 2024.
// Probably more frequent in the future, but still rare.
func (ll *LL2Sync) RequestDt() int64 {
	n := max(1, (ll.APIthrottle-ll.thresholds.Len())/2) // So allow room for Thresholds to be triggered once per hour, and then some
	dt := int64(3600/n) + 1
	return min(dt, 600) // Wait at most 10 minutes
}

func (ll *LL2Sync) NETepoch() int64 {
	if len(ll.Launches) == 0 {
		return 0
	} // TODO: return -1 if API issue, but somehow have to store that we had an issue then.
	return ll.Launches[0].NETepoch.Value
}

func (ll *LL2Sync) Dt() int64 {
	return ll.NETepoch() - time.Now().Unix()
}

// Returns a 4-tuple (sign, H, M, S), where sign is 1 for T-, 0 for T+.
func (ll *LL2Sync) DtTuple() [4]uint8 {
	dt := ll.Dt()
	S := max(dt, -dt)
	H := S / 3600
	S -= H * 3600
	M := S / 60
	S -= M * 60
	var b uint8
	if dt >= 0 {
		b = 1
	} else {
		b = 0
	}
	return [4]uint8{b, uint8(H), uint8(M), uint8(S)}
}

// Performs all the checks and requests information when needed. Should be run every few seconds or so.
func (ll *LL2Sync) Tick() {
	util.GC()

	// TODO

	if ll.thresholds.PassCheck(ll.Dt()) { // Threshold passed: should definitely re-fetch NETs
		ll.GetUpcoming(10)
	}

}

// Get the next n upcoming launches
func (ll *LL2Sync) GetUpcoming(n int) {
	t_min := util.UnixToISO8601(ll.t_min)
	endpoint := fmt.Sprintf("/launches/upcoming/?limit=%d&mode=detailed&include_suborbital=false&ordering=net&net__gt=%s", n, t_min)
	ll.Request(endpoint)
}

func (ll *LL2Sync) Request(endpoint string) {
	var api string
	if ll.Dev {
		api = "lldev"
	} else {
		api = "ll"
	}
	now := util.UnixNow()
	if ll.LastRequestTime > now {
		return // Happens if 429 status happened recently
	}
	ll.LastRequestTime = now

	if err := web.StreamHTTPSJSON(
		fmt.Sprintf("%s.thespacedevs.com", api),
		443,
		fmt.Sprintf("/2.3.0/%s", strings.TrimPrefix(endpoint, "/")),
		10*time.Second,
		ll.UpdateLaunchData,
	); err != nil {
		println("API request failed:", err.Error())
	}
	// TODO:
	//     def request(self, endpoint) -> medea.LazyRequest | None:
	//         try:
	//             response = medea.LazyRequest(url, timeout=10.)
	//             if response.status_code == 429: # Too many requests
	//                 response_throttle = requests.get("https://ll.thespacedevs.com/2.3.0/api-throttle/") # Just use requests lib, this is a small JSON
	//                 self.lastrequesttime = time.time() + response_throttle.json()["next_use_secs"]
	//                 return
	//             elif response.status_code == 200: return response
	//             else: return
}

func (ll *LL2Sync) UpdateLaunchData(decoder *json.Decoder) error {
	d := 0 // Offset for indexing (e.g., set d=2 if we must skip ["results"][i])
	i := 0 // Number of launch we are at in the response (for indexing <new>)
	var launches []Launch
	launches = append(launches, Launch{})
	for el, err := range util.IterJSON(decoder) {
		if err != nil {
			return err
		}

		// API either returns a pure launch, or an object like {<request_metadata>, "results": [<launch(es)>]}
		if el.Path[0] == "results" { // Response includes some metadata, so ignore that
			d = 2
			i = el.Path[1].(int)
			if len(launches) <= i {
				launches = append(launches, Launch{})
			}
		}
		l := &launches[i]
		subpath := el.Path[d:]
		switch len(subpath) {
		case 1:
			if subpath[0] == "id" {
				l.ID.Set(el.Value.(string))
			} else if subpath[0] == "net" {
				if err := l.SetNET(el.Value.(string)); err != nil {
					return err
				}
			} else if subpath[0] == "name" {
				s := strings.Split(el.Value.(string), " | ") // Failsafe when not using detailed mode
				if len(s) != 2 {
					continue
				}
				l.NameRocket.Set(s[0])
				l.NamePayload.Set(s[1])
			}
		case 2:
			if subpath[0] == "net_precision" && subpath[1] == "id" {
				if val, err := el.Value.(json.Number).Int64(); err != nil {
					return err
				} else {
					l.NETprecisionID.Set(val)
				}
			} else if subpath[0] == "status" { // Dict with "id", "name", "abbrev" and "description"
				switch subpath[1] {
				case "id":
					if val, err := el.Value.(json.Number).Int64(); err != nil {
						return err
					} else {
						l.Status.ID.Set(val)
					}
				case "name":
					l.Status.Name.Set(el.Value.(string))
				case "abbrev":
					l.Status.Abbrev.Set(el.Value.(string))
				}
			} else if subpath[0] == "image" && subpath[1] == "thumbnail_url" {
				l.ImgThumbURL.Set(el.Value.(string))
			} else if subpath[0] == "mission" && subpath[1] == "name" {
				l.NamePayload.Set(el.Value.(string))
			} else if subpath[0] == "pad" && subpath[1] == "name" {
				l.Pad.Set(el.Value.(string))
			} else if subpath[0] == "launch_service_provider" && subpath[1] == "name" {
				l.LSP.Set(el.Value.(string))
			}
		case 3:
			if subpath[0] == "rocket" && subpath[1] == "configuration" && subpath[2] == "full_name" {
				l.NameRocket.Set(el.Value.(string))
			} else if subpath[0] == "pad" && subpath[1] == "location" && subpath[2] == "name" {
				l.PadLocation.Set(el.Value.(string))
			}
		case 0:
			continue
		}

		// Country codes are found in many places throughout the JSON.
		// Set country in increasing order of appropriateness:
		if priority, ok := countryPriority(subpath); ok && (l.Country.Alpha2Code == "" || priority < l.Country.Priority) {
			l.Country.Alpha2Code = el.Value.(string)
			l.Country.Priority = priority
		}
	}

	// Alright! We now have a new launch object.
	// Let's merge it with any existing ones.
	for _, newLaunch := range launches {
		if idx := slices.IndexFunc(ll.Launches, func(l Launch) bool {
			return l.ID == newLaunch.ID
		}); idx >= 0 { // Found
			if err := ll.Launches[idx].Merge(newLaunch); err != nil {
				return err
			}
		} else { // New launch
			ll.Launches = append(ll.Launches, newLaunch)
		}
	}

	// Remove launches whose NET is in the distant past (before ll.Tmin())
	slices.DeleteFunc(ll.Launches, func(l Launch) bool {
		return l.NETepoch.IsSet && l.NETepoch.Value < ll.Tmin()
	})

	// Sort launches from soonest to latest (in case times would have changed)
	slices.SortFunc(ll.Launches, func(l1, l2 Launch) int {
		return int(l1.NETepoch.Value - l2.NETepoch.Value)
	})

	ll.LastRequestTime = util.UnixNow() // Just to be safe, because UpdateLaunchdata can take a while to run
	return nil
}

func countryPriority(path []any) (int, bool) {
	if len(path) == 6 &&
		path[0] == "rocket" && path[1] == "configuration" &&
		path[2] == "manufacturer" && path[3] == "country" &&
		path[4] == 0 && path[5] == "alpha_2_code" {
		return 0, true
	}
	if len(path) == 3 &&
		path[0] == "launch_service_provider" && path[1] == "country" &&
		path[2] == "alpha_2_code" {
		return 1, true
	}
	if len(path) == 6 &&
		path[0] == "mission" && path[1] == "agencies" &&
		path[2] == 0 && path[3] == "country" &&
		path[4] == 0 && path[5] == "alpha_2_code" {
		return 2, true
	}
	if len(path) == 3 &&
		path[0] == "pad" && path[1] == "country" &&
		path[2] == "alpha_2_code" {
		return 3, true
	}
	if len(path) == 6 &&
		path[0] == "pad" && path[1] == "agencies" &&
		path[2] == 0 && path[3] == "country" &&
		path[4] == 0 && path[5] == "alpha_2_code" {
		return 4, true
	}
	return 0, false
}

func CheckField(path, subpath []any) bool {
	if len(path) != len(subpath) {
		return false
	}
	for i := range path {
		if path[i] != subpath[i] {
			return false
		}
	}
	return true
}
