package iplocator

const defaultLan = "en"

// MaxMindConfig is the data file configuration information provided by maxmind.
type MaxMindConfig struct {
	// DBCity city db file path. the contents of the DB file will determine the IP data to be parsed.
	// if you pass the GeoIP2-City.mmdb file, it will return all the information about the city area and country,
	// and if you pass GeoIP2-Country.mmdb, you will know that it will return the home information.
	DBFilePath string
}

type City struct {
	GeoNameID int64             `maxminddb:"geoname_id"`
	Names     map[string]string `maxminddb:"names"`
}

// GetNameByLanguage get the  name by the specified language,
// returns English if not found by specified language.
func (c *City) GetNameByLanguage(language string) string {
	if c == nil || len(c.Names) == 0 {
		return ""
	}

	name, ok := c.Names[language]
	if ok {
		return name
	}

	return c.Names[defaultLan]
}

type Region struct {
	ISOCode string            `maxminddb:"iso_code"`
	Names   map[string]string `maxminddb:"names"`
}

// GetNameByLanguage get the  name by the specified language,
// returns English if not found by specified language.
func (c *Region) GetNameByLanguage(language string) string {
	if c == nil || len(c.Names) == 0 {
		return ""
	}

	name, ok := c.Names[language]
	if ok {
		return name
	}

	return c.Names[defaultLan]
}

// Record is all content after IP resolution, including all localized content
type Record struct {
	City         City     `maxminddb:"city"`
	Country      Region   `maxminddb:"country"`
	Subdivisions []Region `maxminddb:"subdivisions"`
}

func (r *Record) GetProvinceInfoByLanguage(language string) *Region {
	if r == nil {
		return nil
	}

	for i := range r.Subdivisions {
		tmp := r.Subdivisions[i]
		if tmp.GetNameByLanguage(language) != "" {
			return &tmp
		}
	}

	if len(r.Subdivisions) > 0 {
		return &r.Subdivisions[0]
	}

	return nil
}

func (r *Record) TransParseResult(language string) *ParseResult {
	if r == nil {
		return &ParseResult{}
	}

	pr := new(ParseResult)
	pr.CountryISOCode = r.Country.ISOCode
	pr.CountryName = r.Country.GetNameByLanguage(language)
	pr.CityGeoID = r.City.GeoNameID
	pr.CityName = r.City.GetNameByLanguage(language)
	p := r.GetProvinceInfoByLanguage(language)
	if p != nil {
		pr.ProvinceISOCode = p.ISOCode
		pr.ProvinceName = p.GetNameByLanguage(language)
	}

	return pr
}

// ParseResult ip return value after parsing, only one language is returned, default returns english.
type ParseResult struct {
	CountryISOCode  string
	CountryName     string
	ProvinceISOCode string
	ProvinceName    string
	CityGeoID       int64
	CityName        string
}
