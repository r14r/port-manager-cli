Output docs/assets/images/demo-scan.gif

Set Shell "bash"
Set FontSize 15
Set Width 1240
Set Height 680
Set Padding 20
Set WindowBar Colorful
Set BorderRadius 10
Set Theme "Catppuccin Mocha"
Set TypingSpeed 32ms

Hide
Type `export PATH="$PWD/bin:$PATH"`
Enter
Type `export PORT_MANAGER_CONFIG="/tmp/pm-vhs-scan.yaml"`
Enter
Type `rm -f "$PORT_MANAGER_CONFIG" && rm -rf /tmp/pm-vhs-demo-app && mkdir -p /tmp/pm-vhs-demo-app/{web,api}`
Enter
Type `printf "FRONTEND_PORT=68000\nBACKEND_PORT=68100\nOLLAMA_HOST=http://127.0.0.1:68434\n" > /tmp/pm-vhs-demo-app/.env`
Enter
Type `printf "services:\n  backend:\n    ports:\n      - \"68100:8000\"\n  ollama:\n    ports:\n      - \"68434:11434\"\n" > /tmp/pm-vhs-demo-app/compose.yaml`
Enter
Type `printf '{"dependencies":{"vue":"^3.5.0"},"devDependencies":{"vite":"^6.0.0"},"scripts":{"dev":"vite --port 68000"}}\n' > /tmp/pm-vhs-demo-app/web/package.json`
Enter
Type `printf 'from fastapi import FastAPI\nimport uvicorn\napp = FastAPI()\nuvicorn.run(app, port=68100)\n' > /tmp/pm-vhs-demo-app/api/main.py`
Enter
Type `cd /tmp/pm-vhs-demo-app`
Enter
Type `export PS1="\[\033[1;36m\]❯\[\033[0m\] "`
Enter
Type "clear"
Enter
Sleep 400ms
Show

Sleep 500ms
Type "# Scan current folder for apps & port definitions"
Enter
Sleep 300ms
Type "port-manager scan"
Enter
Sleep 2.8s
Screenshot docs/assets/images/screenshot-scan.png

Type "clear"
Enter
Sleep 300ms

Type "# Register discovered ports directly into ports.yaml"
Enter
Sleep 300ms
Type "port-manager scan --register --group Linedance --name 20_APPS_Web --range 68000-68999"
Enter
Sleep 2.4s

Type "# Verify no unregistered ports remain"
Enter
Sleep 300ms
Type "port-manager scan --unregistered"
Enter
Sleep 2.2s

Hide
Type `rm -rf /tmp/pm-vhs-demo-app "$PORT_MANAGER_CONFIG"`
Enter
Show
