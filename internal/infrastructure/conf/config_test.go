package conf

import (
	"testing"

	lconfig "github.com/pinguo-icc/kratos-library/v2/conf"
)

func TestFHRConfigLoadsOAEmailMobileMappings(t *testing.T) {
	var bootstrap Bootstrap
	option := lconfig.NewDefaultOption().WithConfigFilePath("../../../configs")
	if err := lconfig.Load("fhr", &bootstrap, option); err != nil {
		t.Fatalf("load fhr config: %v", err)
	}
	if bootstrap.OALogin == nil {
		t.Fatal("oaLogin config is nil")
	}

	want := map[string]string{
		"xuying@camera360.com":     "18008008005",
		"fenghaoran@camera360.com": "18048530227",
	}
	for _, mapping := range bootstrap.OALogin.EmailMobileMappings {
		if wantMobile, ok := want[mapping.Email]; ok && wantMobile == mapping.Mobile {
			delete(want, mapping.Email)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing emailMobileMappings: %#v", want)
	}
}
