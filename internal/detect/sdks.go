package detect

import sdkcatalog "github.com/rentonhead/sailyard/sdk-catalog"

func lookupSDK(ecosystem, pkg string) *sdkcatalog.Entry {
	return sdkcatalog.Lookup(ecosystem, pkg)
}
