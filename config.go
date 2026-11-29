package main

import (
	_ "embed"
	"flag"
	"fmt"
	"log"
	"math"
	"os"

	"github.com/nothub/ts3snap/internal/buildinfo"
)

var host string
var port uint
var proto string
var user string
var pass string
var key string
var secret string
var srvId uint
var urlPath string
var sslInsecure bool
var ftPort uint

var keepFiles bool

//go:embed USAGE.txt
var usage string

func flags() {

	flag.Usage = func() {
		log.Print(usage)
	}

	// global options
	flag.StringVar(&host, "host", "localhost", "")
	flag.UintVar(&port, "port", 10022, "")
	flag.StringVar(&proto, "proto", "", "")
	// Env values only replace the defaults, so a given flag still wins.
	// The env keeps credentials out of the process list.
	flag.StringVar(&user, "user", envOr("TS3SNAP_USER", "serveradmin"), "")
	flag.StringVar(&pass, "pass", envOr("TS3SNAP_PASS", ""), "")
	flag.StringVar(&key, "key", "", "")
	flag.StringVar(&secret, "secret", envOr("TS3SNAP_SECRET", ""), "")
	flag.UintVar(&srvId, "srvid", 1, "")
	flag.StringVar(&urlPath, "url-path", "", "")
	flag.BoolVar(&sslInsecure, "ssl-insecure", false, "")
	flag.UintVar(&ftPort, "ft-port", 30033, "")

	// command options (deploy)
	flag.BoolVar(&keepFiles, "keepfiles", false, "")

	// this is annoying
	h1 := flag.Bool("h", false, "")
	h2 := flag.Bool("help", false, "")
	ver := flag.Bool("version", false, "")

	flag.Parse()

	// help requested
	if *h1 || *h2 || flag.Arg(0) == "help" {
		fmt.Print(usage)
		os.Exit(0)
	}

	// version requested
	if *ver || flag.Arg(0) == "version" {
		fmt.Println(buildinfo.String())
		os.Exit(0)
	}

	// guess protocol by port
	if proto == "" {
		switch port {
		case 10011:
			proto = "raw"
		case 10022:
			proto = "ssh"
		case 80, 8080, 10080:
			proto = "http"
		case 443, 8443, 10443:
			proto = "https"
		default:
			log.Println("Unable to guess protocol!")
			log.Fatalln("Protocol flag (--proto) is required.")
		}
	}

	// validate

	if host == "" {
		log.Fatalf("Invalid server query address: %v", host)
	}

	if port < 1 || port > math.MaxUint16 {
		log.Fatalf("Invalid server query port: %v", port)
	}

	if ftPort < 1 || ftPort > math.MaxUint16 {
		log.Fatalf("Invalid file transfer port: %v", ftPort)
	}

	if srvId < 1 {
		log.Fatalf("Invalid virtual server id: %v\n", srvId)
	}

}

func envOr(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}
