package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/netip"
	"os"
	"github.com/caarlos0/env/v11"
)

type config struct {
	Token string `env:"CLOUDFLARE_API_TOKEN"`
	Zone string `env:"CLOUDFLARE_DNS_ZONE"`
	Record string `env:"CLOUDFLARE_DNS_RECORD"`
	Domain string `env:"CLOUDFLARE_DNS_DOMAIN"`
}

var cfg config


const dnstype = "A"
const filepath = ".update-dns.cfg"

type payload struct {
	Content netip.Addr `json:"content"`
	Name    string     `json:"name"`
	Dnstype string     `json:"type"`
}

func main() {

cfg := env.Must(env.ParseAs[config]())
var url = fmt.Sprintf("https://api.cloudflare.com/client/v4/zones/%s/dns_records/%s", cfg.Zone, cfg.Record)

	mydns := payload{
		Name:    cfg.Domain,
		Dnstype: dnstype,
	}

	f, err := os.ReadFile(filepath)
	if err != nil {
		switch {
		case errors.Is(err, os.ErrNotExist):
			log.Printf("creating config file %s\n", filepath)
		 	_, err = os.Create(filepath)
			if err != nil {
				fmt.Println("here")
				log.Fatal(err)
			}
		default:
			log.Fatal(err)
		}
	}

	get_ip, err := http.Get("https://ipinfo.io/ip")
	if err != nil {
		log.Fatal(err)
	}
	ipaddr, err := netip.ParseAddr(readbody(get_ip))
	if err != nil {
		log.Fatal(err)
	}
	if ipaddr.String() == string(f) {
		log.Printf("Public IP %s has not changed. Exiting\n", ipaddr.String())
        os.Exit(0)


	}
	log.Printf("Public ip is %s\n", ipaddr.String())
	os.WriteFile(filepath, []byte(ipaddr.String()), 0644)
	mydns.Content = ipaddr

	jsonpayload, err := json.Marshal(mydns)
	if err != nil {
		log.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPut, url, bytes.NewBuffer(jsonpayload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", cfg.Token))
	if err != nil {
		log.Fatal(err)
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}

	log.Println(resp.StatusCode, "--", readbody(resp))

}

func readbody(resp *http.Response) string {
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Print("error reading response\n")
	}

	if resp.StatusCode != http.StatusOK {
		log.Printf("Non 200 response code received from: %s \n", resp.Request.URL)
	}
	return string(body)
}
