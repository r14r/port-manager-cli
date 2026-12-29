Output docs/assets/images/demo-overview.gif

Set Shell "bash"
Set FontSize 14
Set Width 1320
Set Height 640
Set Padding 20
Set WindowBar Colorful
Set BorderRadius 10
Set Theme "Catppuccin Mocha"
Set TypingSpeed 32ms

Hide
Type `export PATH="$PWD/bin:$PATH"`
Enter
Type `export PORT_MANAGER_CONFIG="/tmp/pm-vhs-overview.yaml"`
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
Type "# 1. Add a single-port service"
Enter
Sleep 300ms
Type `port-manager add -g infra -n postgres -p 5432 -P "Local PostgreSQL" -a /usr/local/var/postgres`
Enter
Sleep 1.8s

Type "# 2. Add a multi-port app with a port range and named ports"
Enter
Sleep 300ms
Type `port-manager add Linedance/20_APPS_Web -r 68000-68999 --ports "Backend=68100,Frontend=68000,Ollama=68434" -P "Linedance Web App" -a /Projects/Linedance/20_APPS_Web`
Enter
Sleep 2.2s

Type "clear"
Enter
Sleep 300ms

Type "# 3. List grouped overview and expanded flat view"
Enter
Sleep 300ms
Type "port-manager list"
Enter
Sleep 2.2s

Type "port-manager list --flat --sort port"
Enter
Sleep 2.4s
Screenshot docs/assets/images/screenshot-list.png

Type "# 4. Check port availability"
Enter
Sleep 300ms
Type "port-manager check 68100"
Enter
Sleep 2.2s

Hide
Type `rm -f "$PORT_MANAGER_CONFIG"`
Enter
Show
