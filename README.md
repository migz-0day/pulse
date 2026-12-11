## Pulse
A website uptime monitoring tool that checks whether a website is reachable and reports its HTTP statusand response time.

![pulse example](./docs/assets/pulsev1.png)

## Features
- check a website 
- Display webesite`s HTTP status
- Measure and display reponse time in milliseconds
- Return JSON response from Go 
- Show result in a simple web dashboard

## Tech Stack
- Html and css
- javaScript
- Go

>[!NOTE]
i was not able to fix the testing issue
## Run locally
### requirements
- Go

<!--
## starting
clone the repo
```bash
git clone https://migz-0day/pulse.git
cd pulse
```
start
```bash
go run .
```
open `http://localhost:8080` enter a website url and click check
-->
### pulse
requet body
```json
{
    "url":"https://github.com"
}
```
response
```json
{
    "url":"http://github.com",
    "status":"200 ok",
    "response":"123.45"
}
```
the response time vary on website network conditions
### Error response
```json
{
    "error":"invalid json body"
}
```
