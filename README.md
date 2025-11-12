# IPSync Cloudflare

Keep Cloudflare DNS A records in sync with your IP address.


### Build

To build for Linux

```shell
  make build-amd64
```

### Run

Get your Cloudflare API token from https://dash.cloudflare.com/profile/api-tokens and set it in your env

```shell
export CLOUDFLARE_API_TOKEN=<your token> 
```

Get your DNS zone ID from your domain at https://dash.cloudflare.com.

Run the script
```shell
./bin/ipsync-cf --zone-id <your zone id> --target <A record 1> --target <A record 2>...
```

Set it up as a cronjob to keep your dynamic IP address updated.
