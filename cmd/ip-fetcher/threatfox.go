package main

import (
	"net/http"
	"os"

	"github.com/jonhadfield/ip-fetcher/providers/threatfox"

	"github.com/urfave/cli/v2"
)

const mockThreatFoxAuthKey = "mock-auth-key"

func threatfoxCmd() *cli.Command {
	downloadURL, err := threatfox.ExportURL(mockThreatFoxAuthKey)
	if err != nil {
		downloadURL = threatfox.ExportBaseURL
	}

	return providerCommand(providerSpec{
		name:      "threatfox",
		helpName:  "abuse.ch ThreatFox recent C2 indicators",
		usage:     "abuse.ch ThreatFox (recent malware C2 ip:port indicators)",
		dataFile:  "threatfox.json",
		linesFile: "threatfox-prefixes.txt",
		mockEnv:   "IP_FETCHER_MOCK_THREATFOX",
		mocks: []mockSource{
			{downloadURL, "../../providers/threatfox/testdata/threatfox.json"},
		},
		newProvider: func() (func() ([]byte, http.Header, int, error), func() (any, error), *http.Client) {
			p := threatfox.New()
			if isEnvEnabled("IP_FETCHER_MOCK_THREATFOX") {
				p.AuthKey = mockThreatFoxAuthKey
			} else {
				p.AuthKey = os.Getenv("THREATFOX_API_KEY")
			}

			return p.FetchData, func() (any, error) { return p.Fetch() }, p.Client.HTTPClient
		},
	})
}
