package eureka

import "encoding/xml"

type Applications struct {
	XMLName xml.Name      `xml:"applications"`
	Apps    []Application `xml:"application"`
}

type Application struct {
	XMLName   xml.Name   `xml:"application"`
	Name      string     `xml:"name"`
	Instances []Instance `xml:"instance"`
}

type Instance struct {
	XMLName                       xml.Name `xml:"instance"`
	InstanceID                    string   `xml:"instanceId"`
	HostName                      string   `xml:"hostName"`
	App                           string   `xml:"app"`
	IPAddr                        string   `xml:"ipAddr"`
	Status                        string   `xml:"status"`
	OverriddenStatus              string   `xml:"overriddenstatus"`
	Port                          Port     `xml:"port"`
	SecurePort                    Port     `xml:"securePort"`
	CountryID                     int      `xml:"countryId"`
	HomePageURL                   string   `xml:"homePageUrl"`
	StatusPageURL                 string   `xml:"statusPageUrl"`
	HealthCheckURL                string   `xml:"healthCheckUrl"`
	VipAddress                    string   `xml:"vipAddress"`
	SecureVipAddress              string   `xml:"secureVipAddress"`
	IsCoordinatingDiscoveryServer bool     `xml:"isCoordinatingDiscoveryServer"`
	LastUpdatedTimestamp          int64    `xml:"lastUpdatedTimestamp"`
	LastDirtyTimestamp            int64    `xml:"lastDirtyTimestamp"`
	ActionType                    string   `xml:"actionType"`
}

type Port struct {
	Port    int  `xml:",chardata"`
	Enabled bool `xml:"enabled,attr"`
}
