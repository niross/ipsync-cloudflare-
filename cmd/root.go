package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

const IPDetectURL = "https://api.bigdatacloud.net/data/client-ip"
const cloudflareBaseAPIURL = "https://api.cloudflare.com/client/v4"

var (
	targets          []string
	cloudflareZoneID string
)

type IPDetectResponse struct {
	IpString string `json:"ipString"`
	IpType   string `json:"ipType"`
}

type CloudflareDNSRecord struct {
	Name    string `json:"name"`
	Type    string `json:"type"`
	Content string `json:"content"`
	ID      string `json:"id"`
}

type CloudflareDNSRecordResponse struct {
	Result []CloudflareDNSRecord `json:"result"`
}

type CloudflarePatchDNSRecordRequest struct {
	Content string `json:"content"`
}

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "ipsync",
	Short: "Keep a public IP address in sync with A/AAAA records on Cloudflare",
	Run: func(cmd *cobra.Command, args []string) {
		if len(targets) == 0 {
			fmt.Println("No targets specified. Use --target <value>")
			return
		}

		cloudflareAPIToken := os.Getenv("CLOUDFLARE_API_TOKEN")
		if cloudflareAPIToken == "" {
			fmt.Println("You must set the CLOUDFLARE_API_TOKEN environment variable.")
			return
		}

		client := &http.Client{}

		// Get the current IP address
		ipResp, err := http.Get(IPDetectURL)
		if err != nil {
			log.Fatal(err)
			return
		}
		defer ipResp.Body.Close()
		ipBody, err := io.ReadAll(ipResp.Body)
		var ipDetectResponse IPDetectResponse
		if err = json.Unmarshal(ipBody, &ipDetectResponse); err != nil {
			log.Fatal(err)
		}
		publicIP := ipDetectResponse.IpString

		fmt.Println("Current IP Address:", publicIP)

		domainsURL := fmt.Sprintf("%s/zones/%s/dns_records", cloudflareBaseAPIURL, cloudflareZoneID)

		// Get the current A targetRecords
		domainsReq, err := http.NewRequest("GET", domainsURL+"?type=A", nil)
		if err != nil {
			log.Fatal(err)
		}
		domainsReq.Header.Set("Authorization", "Bearer "+cloudflareAPIToken)
		domainsReq.Header.Set("Accept", "application/json")

		resp, err := client.Do(domainsReq)
		if err != nil {
			log.Fatal(err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			log.Fatalf("Cloudflare API error: %s\nBody: %s", resp.Status, string(body))
		}

		var recordsResp CloudflareDNSRecordResponse
		if err := json.Unmarshal(body, &recordsResp); err != nil {
			log.Fatal(err)
		}

		targetRecords := make(map[string]struct{})
		for _, t := range targets {
			targetRecords[strings.ToLower(t)] = struct{}{}
		}

		// Make a map of A record name to record
		dnsRecords := make(map[string]CloudflareDNSRecord)
		for _, r := range recordsResp.Result {
			dnsRecords[r.Name] = r
		}

		for _, t := range targets {
			var dnsRecord CloudflareDNSRecord
			found := false
			for _, d := range dnsRecords {
				if strings.HasPrefix(d.Name, t+".") {
					dnsRecord = d
					found = true
					break
				}
			}
			if !found {
				fmt.Println("No A record found for target `" + t)
				return
			}

			// If the current public IP is different from the dns record target IP update it on the nameserver
			if dnsRecord.Content != publicIP {
				fmt.Println("Updating A record `" + t + "` target from " + dnsRecord.Content + " to " + publicIP)
				putData := CloudflarePatchDNSRecordRequest{Content: publicIP}
				jsonBody, err := json.Marshal(putData)
				if err != nil {
					log.Fatalf("Error marshalling JSON: %s", err)
				}
				patchReq, err := http.NewRequest("PATCH", fmt.Sprintf("%s/%s", domainsURL, dnsRecord.ID), bytes.NewBuffer(jsonBody))
				if err != nil {
					log.Fatal(err)
				}
				patchReq.Header.Set("Authorization", "Bearer "+cloudflareAPIToken)
				patchReq.Header.Set("Content-Type", "application/json")
				resp, err := client.Do(patchReq)
				if err != nil {
					log.Fatal(err)
				}
				if resp.StatusCode < 200 || resp.StatusCode >= 300 {
					log.Fatalf("Cloudflare API error: %s\nBody: %s", resp.Status, string(body))
				}
			}
		}
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().StringVarP(&cloudflareZoneID, "zone-id", "z", "", "The ID for the zone on Cloudflare")
	rootCmd.Flags().StringSliceVarP(&targets, "target", "t", targets, "Target A records to be synced")
	rootCmd.MarkFlagRequired("zone-id")
}
