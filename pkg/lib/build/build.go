package build

/* gocmd.sh 代替原版 go
#!/bin/sh

#在 ~/.bash_profile 中设置 alias go=/data/dev/gocmd.sh

export GOFLAGS="-ldflags=-X=minus_screen_report/pkg/lib/build.buildTime=$(date '+%Y%m%d%H%M%S')"
/data/dev/GoRoot/bin/go "$@"
*/

var buildTime = "unknown"

func BuildTime() string { return buildTime }
