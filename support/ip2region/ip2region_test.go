package ip2region

import "testing"

func TestRegionLayouts(t *testing.T) {
	for layout, raw := range map[RegionLayout]string{
		LayoutLegacy:      "中国|0|浙江省|杭州市|阿里",
		LayoutWithISOCode: "中国|浙江省|杭州市|阿里|CN",
	} {
		fields, err := parseRegion(raw, layout)
		if err != nil || fields[RegionTypeCountry] != "中国" || fields[RegionTypeProvince] != "浙江省" || fields[RegionTypeCity] != "杭州市" || fields[RegionTypeISP] != "阿里" {
			t.Fatalf("layout %v: %v, %v", layout, fields, err)
		}
	}
	if _, err := parseRegion("bad", LayoutWithISOCode); err == nil {
		t.Fatal("accepted invalid record")
	}
}
