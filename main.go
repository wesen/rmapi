package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/juruen/rmapi/api"
	"github.com/juruen/rmapi/config"
	"github.com/juruen/rmapi/log"
	"github.com/juruen/rmapi/shell"
	"github.com/juruen/rmapi/version"
)

const AUTH_RETRIES = 3

func parseOfflineCommands(cmd []string) bool {
	if len(cmd) == 0 {
		return false
	}

	switch cmd[0] {
	case "reset":
		configFile, err := config.ConfigPath()
		if err != nil {
			log.Error.Fatalln(err)
		}
		if err := os.Remove(configFile); err != nil {
			log.Error.Fatalln(err)
		}
		return true
	case "version":
		fmt.Println(version.Version)
		return true
	}
	return false
}

func main() {
	ni := flag.Bool("ni", false, "not interactive (prevents asking for code)")
	jsonOutput := flag.Bool("json", false, "output in JSON format")
	flag.Usage = func() {
		fmt.Println(`
  help		detailed commands, but the user needs to be logged in

Offline Commands:
  version	prints the version
  reset		removes the config file `)

		flag.PrintDefaults()
	}
	flag.Parse()
	otherFlags := flag.Args()
	if parseOfflineCommands(otherFlags) {
		return
	}

	var ctx api.ApiCtx
	var err error
	var userInfo *api.UserInfo

	for i := 0; i < AUTH_RETRIES; i++ {
		authCtx, err2 := api.AuthHttpCtx(i > 0, *ni)
		if err2 != nil {
			log.Trace.Println(err2)
			err = err2
			if i < AUTH_RETRIES-1 {
				time.Sleep(time.Duration(250*(1<<i)) * time.Millisecond)
			}
			continue
		}

		userInfo, err = api.ParseToken(authCtx.Tokens.UserToken)
		if err != nil {
			log.Trace.Println(err)
			if i < AUTH_RETRIES-1 {
				time.Sleep(time.Duration(250*(1<<i)) * time.Millisecond)
			}
			continue
		}

		ctx, err = api.CreateApiCtx(authCtx, userInfo.SyncVersion)
		if err != nil {
			log.Trace.Println(err)
			if i < AUTH_RETRIES-1 {
				time.Sleep(time.Duration(250*(1<<i)) * time.Millisecond)
			}
		} else {
			break
		}
	}

	if err != nil {
		log.Error.Fatal("failed to build documents tree, last error: ", err)
	}

	err = shell.RunShell(ctx, userInfo, otherFlags, *jsonOutput)

	if err != nil {
		log.Error.Println("Error: ", err)

		os.Exit(1)
	}
}
