# ascii-art-web-stylize

![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)
![HTML](https://img.shields.io/badge/HTML-E34F26?logo=html5&logoColor=white)
![CSS](https://img.shields.io/badge/CSS-1572B6?logo=css3&logoColor=white)
![Reboot01](https://img.shields.io/badge/Reboot01-Go%20track-111111)

A styled version of [ascii-art-web](https://github.com/NaserAlrayes/ascii-art-web). The goal of this project was to make the site look good and be easy to use, while keeping the same Go server.

## Run it

```bash
go run .
```

Then open http://localhost:8080

## What changed from ascii-art-web

- A full visual redesign of the page in plain CSS (no frameworks)
- A dedicated, styled error page for 400, 404, 405 and 500
- Clear feedback when the input is wrong
- Static files served through their own handler, so unknown files return a proper 404

## Features

- Three banner fonts: **standard**, **shadow** and **thinkertoy**
- Text up to 50 characters, with multi-line input
- Standard library only: `net/http` and `html/template`

## Routes

| Route | Method | What it does |
|---|---|---|
| `/` | GET | Main page with the form |
| `/ascii-art` | POST | Turns the form text into ASCII art |
| `/style/` | GET | CSS files |

## Project structure

```
ascii-art-web-stylize/
├── main.go             starts the server and registers the routes
├── handlers.go         page, form, style and error handlers
├── functions/          loads banners and builds the ASCII art
├── art/                banner font files
├── templates/          index.html and error.html
└── style/              CSS
```

## Authors

- **Naser Alrayes** (nalrayes)
- **Khalid Albuainain** (kalbuain)

Built at [Reboot01](https://reboot01.com) in Bahrain, part of the 01 Edu curriculum.

Next: [ascii-art-web-docker](https://github.com/NaserAlrayes/ascii-art-web-docker) runs this site in a Docker container.
