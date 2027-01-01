package ll2

import (
	"CountdownClock/util"
	"errors"
	"fmt"
)

type Launch struct {
	ID             Property[string]
	NET            Property[string]
	NETepoch       Property[int64]
	NETprecisionID Property[int64] // >2: Uncertainty >1h, so probably not interesting to show on clock
	Status         Status
	ImgThumbURL    Property[string]
	NameRocket     Property[string]
	NamePayload    Property[string]
	Pad            Property[string]
	PadLocation    Property[string]
	LSP            Property[string]
	Country        Country
}

// Sets both NET and NETepoch.
// Returns an error if the input was not parseable.
func (l *Launch) SetNET(net string) error {
	l.NET.Set(net)
	unix, err := util.ISO8601ToUnix(net)
	l.NETepoch.Set(unix)
	return err
}

// Sets both NETepoch and NET.
func (l *Launch) SetNETepoch(epoch int64) {
	l.NETepoch.Set(epoch)
	l.NET.Set(util.UnixToISO8601(epoch))
}

// Sets this launch l's properties to those of L that have been set
// and keeps the properties unchanged that L does not have set.
// Returns an error if the launches have different IDs set.
func (l *Launch) Merge(L Launch) error {
	if l.ID.IsSet && l.ID.Value != L.ID.Value {
		return errors.New("can not merge launches with different ID")
	}
	l.ID.Merge(L.ID)
	l.NET.Merge(L.NET)
	l.NETepoch.Merge(L.NETepoch)
	l.NETprecisionID.Merge(L.NETprecisionID)
	l.Status.ID.Merge(L.Status.ID)
	l.Status.Name.Merge(L.Status.Name)
	l.Status.Abbrev.Merge(L.Status.Abbrev)
	l.ImgThumbURL.Merge(L.ImgThumbURL)
	l.NameRocket.Merge(L.NameRocket)
	l.NamePayload.Merge(L.NamePayload)
	l.Pad.Merge(L.Pad)
	l.PadLocation.Merge(L.PadLocation)
	l.LSP.Merge(L.LSP)
	if l.Country.Priority < L.Country.Priority {
		l.Country = L.Country
	}
	return nil
}

func (l *Launch) String() string {
	return fmt.Sprintf("[%s] %s | %s (%s) from %s", l.Status.Abbrev.Value, l.NET.Value, l.NamePayload.Value, l.NameRocket.Value, l.Pad.Value)
}

type Property[T any] struct {
	Value T
	IsSet bool
}

func (p *Property[T]) Set(value T) {
	p.Value = value
	p.IsSet = true
}

// Sets this property p's value to that of P if the latter is set.
func (p *Property[T]) Merge(P Property[T]) {
	if P.IsSet {
		p.Value = P.Value
		p.IsSet = true
	}
}

func (p *Property[T]) String() string {
	return fmt.Sprint(p.Value)
}

type Status struct { // Ignore description property
	ID     Property[int64]
	Name   Property[string]
	Abbrev Property[string]
}

type Country struct {
	Alpha2Code string
	Priority   int // Higher = more certain that this is the correct country to associate with this launch
}
