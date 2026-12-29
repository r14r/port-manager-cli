Output docs/assets/images/demo-multi-port.gif

Set Shell "bash"
Set FontSize 15
Set Width 1200
Set Height 640
Set Padding 20
Set WindowBar Colorful
Set BorderRadius 10
Set Theme "Catppuccin Mocha"
Set TypingSpeed 32ms

Hide
Type `export PATH="$PWD/bin:$PATH"`
Enter
Type `export PORT_MANAGER_CONFIG="/tmp/pm-vhs-multiport.yaml"`
Enter
Type `rm -f "$PORT_MANAGER_CONFIG"`
Enter
Type `export PS1="\[\033[1;36m\]❯\[\033[0m\] "`
Enter
Type "clear"
Enter
Sleep 400ms
Show

Sleep 500ms
Type "# Register Linedance/20_APPS_Web with range 68000-68999"
Enter
Sleep 300ms
Type `port-manager add Linedance/20_APPS_Web --range 68000-68999 --ports "Backend=68100,Frontend=68000,Ollama=68434" --purpose "Linedance Web App" --path /Projects/Linedance/20_APPS_Web`
Enter
Sleep 2.2s

Type "clear"
Enter
Sleep 300ms

Type "# Add Redis, move Backend to 68105, and remove Ollama"
Enter
Sleep 300ms
Type `port-manager update Linedance/20_APPS_Web --ports "Redis=68200:Cache,Backend=68105" --remove-port Ollama`
Enter
Sleep 2.4s

Type "# Delete a single named port"
Enter
Sleep 300ms
Type "port-manager delete Linedance/20_APPS_Web --port-name Redis"
Enter
Sleep 1.8s

Type "# Inspect final flat port table"
Enter
Sleep 300ms
Type "port-manager list --flat --sort port"
Enter
Sleep 2.6s
Screenshot docs/assets/images/screenshot-multi-port.png

Hide
Type `rm -f "$PORT_MANAGER_CONFIG"`
Enter
Show
