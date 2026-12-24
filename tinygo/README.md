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
