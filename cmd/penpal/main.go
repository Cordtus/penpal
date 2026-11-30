package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/cordtus/penpal/internal/alert"
	"github.com/cordtus/penpal/internal/rpc"
	"github.com/cordtus/penpal/internal/scan"
	"github.com/cordtus/penpal/internal/settings"
)

func main() {
	var (
		file string
		init bool
		test bool
	)
	flag.BoolVar(&init, "init", false, "initialize a new config file")
	flag.BoolVar(&test, "test", false, "validate config, probe each configured rpc, send a test alert, then exit")
	flag.StringVar(&file, "config", "./config.json", "path to the config file")
	flag.StringVar(&file, "c", "./config.json", "path to the config file [shorthand]")
	flag.Parse()
	args := os.Args
	if len(args) > 1 && !strings.HasPrefix(args[1], "-") {
		fmt.Println("invalid argument:", os.Args[1])
		flag.Usage()
		return
	}
	if init {
		if err := settings.New(file); err != nil {
			fmt.Println(err)
		}
		return
	}
	cfg, err := settings.Load(file)
	if err != nil {
		log.Fatal("Failed to load configuration:", err)
	}

	if test {
		client := &http.Client{Timeout: time.Second * 10}
		if err := probeRpcs(cfg, client); err != nil {
			log.Fatal(err)
		}
		if err := alert.Test(cfg, client); err != nil {
			log.Fatal(err)
		}
		fmt.Println("test alert sent successfully")
		return
	}

	for _, network := range cfg.Networks {
		if network.StallTime == 1 {
			fmt.Println("warning! stall time for", network.ChainId, "is set to 1 minute, this may cause more frequent false alerts")
		} else if network.StallTime == 0 {
			fmt.Println("warning! stall check for", network.ChainId, "is disabled")
		}
		if !network.RpcAlert {
			fmt.Println("warning! rpc alerts for", network.ChainId, "are disabled")
		}
	}

	scan.Monitor(cfg)
}

// probeRpcs hits each configured rpc once and reports chain-id + height, so a
// config can be verified end to end without waiting for the first monitor pass.
// Any unreachable rpc fails the run (non-zero exit via log.Fatal).
func probeRpcs(cfg settings.Config, client *http.Client) error {
	failed := false
	for _, network := range cfg.Networks {
		if len(network.Rpcs) == 0 {
			fmt.Println("warn", network.ChainId, "- no rpcs configured")
			continue
		}
		for _, url := range network.Rpcs {
			chainID, height, err := rpc.GetLatestHeight(url, client)
			if err != nil {
				failed = true
				fmt.Println("fail", network.ChainId, url, "-", err)
				continue
			}
			fmt.Println("ok  ", network.ChainId, url, "-", chainID, "at height", height)
		}
	}
	if failed {
		return fmt.Errorf("one or more rpc probes failed")
	}
	fmt.Println("all rpcs reachable")
	return nil
}
