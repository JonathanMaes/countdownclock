# Countdown clock

This repository contains [TinyGo](https://tinygo.org/) source code for a [Raspberry Pico W](https://www.raspberrypi.com/documentation/microcontrollers/pico-series.html#picow-technical-specification)-controlled clock counting down to the next launch, leveraging the [LL2 API](https://thespacedevs.com/llapi).

> [!IMPORTANT]  
> This requires access to a WiFi network: store the name and password of your WiFi network(s) in a new file `web/credentials.go` with the following format:
>
> ```go
> package web
>
> func init() {
>   Credentials = []Credential{
>     {"network_name", "password"},
>     {"second_network", "other_passwd"}
>   }
> }
> ```

The current Wi-Fi implementation connects to the first configured network. It does not scan for available networks or compare signal strengths.

Call `web.Connect()` to connect or reconnect, then `web.SyncTime()` to set the device clock from NTP. `web.StreamJSON(host, port, path, timeout, handler)` issues a plain HTTP GET; `web.StreamHTTPSJSON` uses TLS 1.3. Both pass the response to the handler as a `*json.Decoder`, so parse with `Token()` or decode one item at a time rather than buffering the whole response.

The current HTTPS demo intentionally skips certificate verification and uses the Pico W's non-cryptographic random source. Use it only for public, non-sensitive data. TLS buffers at most one 16 KB record at a time; the JSON response is still streamed.

Build and flash with the task scheduler required by the Pico W network driver:

```shell
tinygo flash -target=pico-w -scheduler=tasks -stack-size=8kb -monitor .\cmd\main.go
```
