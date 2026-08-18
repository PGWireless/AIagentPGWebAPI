package pkg

import (
	"context"
	"fmt"
	"math/rand"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/pinguo-icc/go-base/v2/ierr"
	"github.com/pinguo-icc/operational-basic-svc/pkg/denv"
	"golang.org/x/text/language"
	"k8s.io/apimachinery/pkg/util/sets"

	"github.com/pinguo-icc/field-definitions/api"
	"github.com/pinguo-icc/field-definitions/pkg/fdcache"
)

var mapAllLangs = map[string]string{
	strings.ToLower(language.SimplifiedChinese.String()):  language.SimplifiedChinese.String(),
	strings.ToLower(language.TraditionalChinese.String()): language.TraditionalChinese.String(),
	strings.ToLower(language.English.String()):            language.English.String(),
	strings.ToLower(language.Japanese.String()):           language.Japanese.String(),
	strings.ToLower(language.Thai.String()):               language.Thai.String(),
	strings.ToLower(language.Vietnamese.String()):         language.Vietnamese.String(),
	strings.ToLower(language.Indonesian.String()):         language.Indonesian.String(),
	strings.ToLower(language.Korean.String()):             language.Korean.String(),
	strings.ToLower(language.Spanish.String()):            language.Spanish.String(),
	strings.ToLower(language.Portuguese.String()):         language.Portuguese.String(),
	strings.ToLower(language.French.String()):             language.French.String(),
}

const (
	codeClientLocale = "clientLocale"
	codePriority     = "priority"
)

const (
	LangDefaultLocal = "defaultLocal"
	LangDefault      = "default"
)

var defaultLanguageCodes = []string{LangDefaultLocal, LangDefault}

func IsDefaultLang(lang string) bool {
	for _, l := range defaultLanguageCodes {
		if strings.EqualFold(l, lang) {
			return true
		}
	}
	return false
}

var defLa = &defaultLanguageMatcher{}

type defaultLanguageMatcher struct {
}

// 默认解析器，置信度为：无
func (m *defaultLanguageMatcher) Match(t ...language.Tag) (tag language.Tag, index int, c language.Confidence) {
	var tt language.Tag
	return tt, 0, language.No
}

var defLanguageMatcher = language.NewMatcher([]language.Tag{language.English})

func NewLanguageMatcher(lang, locale string) (language.Matcher, error) {
	if lang == "" && locale == "" {
		return defLanguageMatcher, nil
	}
	// 如果是默认语言，则使用默认解析器，否则语言解析器不能解析
	if IsDefaultLang(lang) {
		return defLa, nil
	}
	// 默认缓存300秒
	ttl := int64(300)
	key := lang

	reqLang := strings.ToLower(lang)
	if tmpLang, ok := mapAllLangs[reqLang]; ok {
		// 固定的语言 可以设置永久
		ttl = 0
		lang = tmpLang
		key = tmpLang
	} else {
		if len(lang) >= 2 {
			key = lang
		} else if len(locale) > 2 {
			key = locale
		}
	}

	matcher, err := fdcache.FindOrSet("language_matcher_"+key, ttl, func() (language.Matcher, error) {
		tags := make([]language.Tag, 0, 2)
		if lang != "" {
			tag, err := language.Parse(lang)
			if err != nil {
				return nil, err
			}
			tags = append(tags, tag)
		}
		if locale != "" && locale != lang {
			tag, err := language.Parse(locale)
			if err != nil {
				return nil, err
			}
			if len(tags) == 0 || tags[0] != tag {
				tags = append(tags, tag)
			}
		}
		return language.NewMatcher(tags), nil
	})
	if err != nil {
		return nil, err
	}
	return matcher, nil
}

type ParseOption func(*parseOptions)

type ParseFunc func(*api.Field, interface{}) (interface{}, error)

func WithConcise(v bool) ParseOption {
	return func(po *parseOptions) {
		po.concise = v
	}
}

func WithParseFunc(code string, fn ParseFunc) ParseOption {
	return func(po *parseOptions) {
		po.parsers[code] = fn
	}
}

func WithContext(ctx context.Context) ParseOption {
	return func(po *parseOptions) {
		po.ctx = ctx
	}
}

func WithGotoGetFunc(fn func(context.Context, string) (*GotoParam, error)) ParseOption {
	return func(po *parseOptions) {
		po.getGoto = fn
	}
}

func WithSkipCodes(codes ...string) ParseOption {
	return func(po *parseOptions) {
		for _, v := range codes {
			po.skippedCode[v] = struct{}{}
		}
	}
}

func WithSplicer(host, scope, env, androidPrefix, iosPrefix string) ParseOption {
	return func(po *parseOptions) {
		po.splicer = html5URLSplicer{
			host:          host,
			scope:         scope,
			env:           env,
			androidPrefix: androidPrefix,
			iosPrefix:     iosPrefix,
		}
	}
}

func WithGray(fPosition, fLan, curPosition []string, curLan string) ParseOption {
	return func(po *parseOptions) {
		po.gray = grayCondition{
			needFiltersPosition:      fPosition,
			needFilterLanguagePrefix: fLan,
			curPosition:              curPosition,
			language:                 curLan,
		}
	}
}

func WithPlatform(platform string) ParseOption {
	return func(po *parseOptions) {
		po.platform = platform
	}
}

func WithGetMaterialLink(fn func(context.Context, string, string) (*TempParamLink, error)) ParseOption {
	return func(po *parseOptions) {
		po.getMaterialLink = fn
	}
}

func WithGetGotoMaterialCategoryLink(fn func(context.Context, string, string) (*TempParamLink, error)) ParseOption {
	return func(po *parseOptions) {
		po.getGotoMaterialCategoryLink = fn
	}
}

func WithOnlyReturnPlatformGotoLink(b bool) ParseOption {
	return func(po *parseOptions) {
		po.onlyReturnPlatformGotoLink = b
	}
}

type parseOptions struct {
	ctx                         context.Context
	concise                     bool
	parsers                     map[string]ParseFunc
	skippedCode                 map[string]struct{}
	splicer                     html5URLSplicer
	getGoto                     func(context.Context, string) (*GotoParam, error)
	getMaterialLink             func(context.Context, string, string) (*TempParamLink, error)
	getGotoMaterialCategoryLink func(context.Context, string, string) (*TempParamLink, error)
	gray                        grayCondition
	platform                    string
	onlyReturnPlatformGotoLink  bool // 只返回对应平台的goto
}

func NewParseOptions() *parseOptions {
	return &parseOptions{}
}

type Parser struct {
	fd *api.FieldsDefinition

	b []*api.Field
	l []*api.Field
}

type TempParamLink struct {
	IOS     string
	Android string
}

type GotoParam struct {
	IOSPrefix     string
	AndroidPrefix string
}

type html5URLSplicer struct {
	host          string
	scope         string
	env           string
	androidPrefix string // 应用内跳转前缀
	iosPrefix     string // 应用内跳转前缀
}

type grayCondition struct {
	language                 string
	needFiltersPosition      []string
	needFilterLanguagePrefix []string
	curPosition              []string
}

func (g *grayCondition) needGray() bool {
	if len(g.needFiltersPosition) == 0 || len(g.needFilterLanguagePrefix) == 0 {
		return false
	}
	nset := sets.NewString(g.needFiltersPosition...)

	filterLan := func() bool {
		lan := strings.ToLower(g.language)
		for _, v := range g.needFilterLanguagePrefix {
			if strings.HasPrefix(lan, strings.ToLower(v)) {
				return true
			}
		}
		return false
	}

	if nset.HasAll(g.curPosition...) && filterLan() {
		return true
	}

	return false
}

func (s *html5URLSplicer) Splice(id string) (androidH5URL, iosH5URL string) {
	// nav_bar=2 是app需要的值，值固定, ios 和 andorid 拼接方式不一样
	tpl := `%s?id=%s&scope=%s&env=%s&nav_bar=2`
	h5URL := fmt.Sprintf(tpl, s.host, id, strings.ToLower(s.scope), strings.ToLower(s.env))
	escapeURL := url.QueryEscape(h5URL)
	if s.androidPrefix != "" {
		androidH5URL = fmt.Sprintf(`%s%s`, s.androidPrefix, escapeURL)
	} else {
		androidH5URL = h5URL
	}

	if s.iosPrefix != "" {
		iosH5 := fmt.Sprintf("%s&browser=WKWebView", h5URL)
		escapeIosURL := url.QueryEscape(iosH5)
		iosH5URL = fmt.Sprintf(`%s%s`, s.iosPrefix, escapeIosURL)
	} else {
		iosH5URL = h5URL
	}

	return
}

func NewParser(fd *api.FieldsDefinition) *Parser {
	r := &Parser{fd: fd, b: make([]*api.Field, 0, 10), l: make([]*api.Field, 0, 10)}

	for _, f := range fd.Fields {
		if f.IsLocalized {
			r.l = append(r.l, f)
		} else {
			r.b = append(r.b, f)
		}
	}

	return r
}

func NewGotoParam(g *api.GoTo) *GotoParam {
	return &GotoParam{
		IOSPrefix:     g.IOSPrefix,
		AndroidPrefix: g.AndroidPrefix,
	}
}

func (p *Parser) Parse(ul language.Matcher, data *FieldsCollection, opts ...ParseOption) (base, localized []E, err error) {
	opt := &parseOptions{
		parsers:     make(map[string]ParseFunc),
		skippedCode: make(map[string]struct{}),
	}

	for _, fn := range opts {
		fn(opt)
	}

	base = make([]E, 0, len(p.b))
	localized = make([]E, 0, len(p.l))

	for _, f := range p.b {
		if _, ok := opt.skippedCode[f.Code]; ok {
			continue
		}
		if opt.platform != "" &&
			f.Platform != api.PlatformType_AllPlatform &&
			!strings.EqualFold(api.PlatformType_name[int32(f.Platform)], opt.platform) {
			continue
		}

		v, err := p.getValue(f, data.Base[f.Code], opt)
		if err != nil {
			return nil, nil, fmt.Errorf("field-definition.pkg: parse value failed, fid=%s code=%s value=%+v err=%v", p.fd.Id, f.Code, data.Base[f.Code], err)
		}
		base = append(base, E{Key: f.Code, Value: v})
	}
	if len(data.Localized) == 0 {
		return
	}

	if len(p.l) > 2 { // except "clientLocale", "priority"
		clientLocaleLoader := SystemFieldLoader[api.SystemFieldType_ClientLocale]
		lItems := make(localeItems, 0, len(data.Localized))
		for idx, v := range data.Localized {
			cl, ok := v[codeClientLocale]
			if !ok {
				continue
			}
			clv, err := clientLocaleLoader(cl)
			if err != nil {
				// ignore
				continue
			}

			clvv, ok := clv.(*ClientLocale)
			if !ok {
				continue
			}

			var priority uint64
			if vp, ok := v[codePriority]; ok {
				rv, err := SystemFieldLoader[api.SystemFieldType_Priority](vp)
				if err == nil {
					if v, ok := rv.(Priority); ok {
						priority = uint64(v)
					}
				}
			}

			lItems = append(lItems, &localeItem{idx: idx, priority: priority, cl: clvv})
		}

		if len(lItems) == 0 {
			return nil, nil, ierr.InvalidArgument("field-definition.pkg: invalid localized data, clientLocale missed", "field-definition.pkg: invalid localized data, clientLocale missed")
		}

		var matchedIdx int
		if matched := lItems.match(ul); matched != nil {
			matchedIdx = matched.idx
		}
		for _, f := range p.l {
			if _, ok := opt.skippedCode[f.Code]; ok {
				continue
			}
			if opt.platform != "" &&
				f.Platform != api.PlatformType_AllPlatform &&
				!strings.EqualFold(api.PlatformType_name[int32(f.Platform)], opt.platform) {
				continue
			}
			switch f.Code {
			case codeClientLocale, codePriority:
				continue
			default:
				v, err := p.getValue(f, data.Localized[matchedIdx][f.Code], opt)
				if err != nil {
					return nil, nil, fmt.Errorf("field-definition.pkg: parse value failed, fid=%s code=%s value=%+v err=%v", p.fd.Id, f.Code, data.Localized[matchedIdx][f.Code], err)
				}
				localized = append(localized, E{Key: f.Code, Value: v})
			}
		}
	}

	return
}

func (p *Parser) getValue(f *api.Field, v interface{}, opt *parseOptions) (ret interface{}, err error) {
	if fn, ok := opt.parsers[f.Code]; ok {
		return fn(f, v)
	}

	var valueLoader ValueLoader
	if f.IsSystematized {
		valueLoader = GetValueLoader(f.SysFieldType)
	} else {
		valueLoader = GetValueLoader(f.CustomizedFieldType)
	}

	if valueLoader == nil {
		return v, nil
	}

	ret, err = valueLoader(v)
	if err != nil {
		return nil, err
	}

	if opt.concise {
		switch f.CustomizedFieldType {
		case api.CustomizedFieldType_File, api.CustomizedFieldType_Image,
			api.CustomizedFieldType_Video, api.CustomizedFieldType_Goto,
			api.CustomizedFieldType_Enumeration:
			switch rv := ret.(type) {
			case *Image:
				ret = rv.ConciseGray(opt.gray.needGray())
			case *Video:
				ret = rv.Concise(opt.gray.needGray())
			case *File:
				ret = rv.Concise()
			case *Goto:
				cgt, err := rv.ConiseCompatibleH5(opt)
				if err != nil {
					return nil, err
				}
				// 当goto类型只下发对应平台的链接地址，需要指定平台，否则会下发双平台
				if opt.onlyReturnPlatformGotoLink && opt.platform != "" {
					ret = PlatformGoto{
						Platform: PlatformType(strings.ToLower(opt.platform)),
						Goto:     *cgt,
					}
				} else {
					ret = cgt
				}
			case *Enumeration:
				ret = rv.Concise(f.GetEnumeration())
			}
		}
	}

	return ret, nil
}

type FieldsCollectionGoto struct {
	Base  []*Goto
	Local [][]*Goto
}

func (f *FieldsCollectionGoto) GetAllMaterialCategoryIDs() map[string][]string {
	ids := map[string]map[string]struct{}{}
	for _, v := range f.Base {
		if v.Type != GotoMaterial {
			continue
		}
		for _, item := range v.Parameters {
			if item.Type == GotoParamType_MaterialCategory {
				if _, ok := ids[item.FieldDef]; !ok {
					ids[item.FieldDef] = map[string]struct{}{}
				}
				if item.Value == "" {
					continue
				}
				ids[item.FieldDef][item.Value] = struct{}{}
			}
		}
	}

	for _, local := range f.Local {
		for _, v := range local {
			if v.Type != GotoMaterial {
				continue
			}
			for _, item := range v.Parameters {
				if item.Type == GotoParamType_MaterialCategory {
					if _, ok := ids[item.FieldDef]; !ok {
						ids[item.FieldDef] = map[string]struct{}{}
					}
					if item.Value == "" {
						continue
					}
					ids[item.FieldDef][item.Value] = struct{}{}
				}
			}
		}
	}
	res := map[string][]string{}
	for code, ids := range ids {
		for id := range ids {
			res[code] = append(res[code], id)
		}
	}

	return res
}
func (f *FieldsCollectionGoto) GetAlllMaterialIDs() map[string][]string {
	ids := map[string]map[string]struct{}{}
	for _, v := range f.Base {
		if v.Type != GotoMaterial {
			continue
		}
		for _, item := range v.Parameters {
			if item.Type == GotoParamType_Material || item.Type == GotoParamType_MaterialChild {
				if _, ok := ids[item.FieldDef]; !ok {
					ids[item.FieldDef] = map[string]struct{}{}
				}
				if item.Value == "" {
					continue
				}
				ids[item.FieldDef][item.Value] = struct{}{}
			}
		}
	}
	for _, local := range f.Local {
		for _, v := range local {
			if v.Type != GotoMaterial {
				continue
			}
			for _, item := range v.Parameters {
				if item.Type == GotoParamType_Material || item.Type == GotoParamType_MaterialChild {
					if _, ok := ids[item.FieldDef]; !ok {
						ids[item.FieldDef] = map[string]struct{}{}
					}
					if item.Value == "" {
						continue
					}
					ids[item.FieldDef][item.Value] = struct{}{}
				}
			}
		}
	}
	res := map[string][]string{}
	for code, ids := range ids {
		for id := range ids {
			res[code] = append(res[code], id)
		}
	}

	return res
}
func (f *FieldsCollectionGoto) GetGotoIDs() []string {
	ids := map[string]struct{}{}
	for _, v := range f.Base {
		if v.Type != GotoMaterial {
			continue
		}
		for _, item := range v.Parameters {
			if item.Type == GotoParamType_GotoParameter {
				if item.Value == "" {
					continue
				}
				ids[item.Value] = struct{}{}
			}
		}
	}
	for _, local := range f.Local {
		for _, v := range local {
			if v.Type != GotoMaterial {
				continue
			}
			for _, item := range v.Parameters {
				if item.Type == GotoParamType_GotoParameter {
					if item.Value == "" {
						continue
					}
					ids[item.Value] = struct{}{}
				}
			}
		}
	}
	res := []string{}
	for id := range ids {
		res = append(res, id)
	}

	return res
}

func (p *Parser) ParseGotoParams(data []byte) (*FieldsCollectionGoto, error) {
	contents := new(FieldsCollection)
	if err := contents.Unmarshal(data); err != nil {
		return nil, err
	}
	res := &FieldsCollectionGoto{
		Base:  []*Goto{},
		Local: make([][]*Goto, len(contents.Localized)),
	}
	loader := GetValueLoader(api.CustomizedFieldType_Goto)
	for _, f := range p.b {
		if !f.IsSystematized && f.CustomizedFieldType == api.CustomizedFieldType_Goto {
			val, ok := contents.Base[f.Code]
			if !ok {
				continue
			}
			gotoval, err := loader(val)
			if err != nil {
				return nil, err
			}
			res.Base = append(res.Base, gotoval.(*Goto))
		}
	}

	for _, f := range p.l {
		if !f.IsSystematized && f.CustomizedFieldType == api.CustomizedFieldType_Goto {
			for i, local := range contents.Localized {
				val, ok := local[f.Code]
				if !ok {
					continue
				}
				gotoval, err := loader(val)
				if err != nil {
					return nil, err
				}
				res.Local[i] = append(res.Local[i], gotoval.(*Goto))
			}
		}
	}

	return res, nil
}

type localeItem struct {
	cl       *ClientLocale
	idx      int
	priority uint64
	c        language.Confidence
}

type localeItems []*localeItem

func (litems localeItems) match(m language.Matcher) *localeItem {
	matched := make(localeItems, 0, 4)
	var defaultLocaleItem *localeItem
	var minPriorityItem *localeItem
	for _, v := range litems {
		switch v.cl.Typ {
		case ClientLocaleDefault:
			if defaultLocaleItem == nil || defaultLocaleItem.priority < v.priority {
				defaultLocaleItem = v
			}
		case ClientLocaleLanguage, ClientLocaleCountry:
			if minPriorityItem == nil || minPriorityItem.priority > v.priority {
				minPriorityItem = v
			}
			// tags := make([]language.Tag, 0, len(v.cl.Selected))
			for _, l := range v.cl.Selected {
				// tags = append(tags, language.Make(l))
				_, _, c := m.Match(language.Make(l))
				if c >= language.High {
					v.c = c
					matched = append(matched, v)
					break
				}
			}

		}
	}

	switch {
	case len(matched) == 1:
		return matched[0]
	case len(matched) > 1:
		sort.Sort(matched)
		return matched[len(matched)-1]
	case defaultLocaleItem != nil:
		return defaultLocaleItem
	default:
		return minPriorityItem
	}
}

func (a localeItems) Len() int      { return len(a) }
func (a localeItems) Swap(i, j int) { a[i], a[j] = a[j], a[i] }
func (a localeItems) Less(i, j int) bool {
	if a[i].c < a[j].c {
		return true
	}
	return a[i].priority < a[j].priority
}

type parserCache struct {
	*Parser
	e time.Time
}

type gotoCache struct {
	*GotoParam
	e time.Time
}

type ParseFactoryOption func(*parseFactoryOptions)

func WithTTL(sec int) ParseFactoryOption {
	return func(pfo *parseFactoryOptions) {
		pfo.ttl = time.Second * time.Duration(sec)
	}
}

type parseFactoryOptions struct {
	ttl time.Duration
}

// ParserFactory factory for acquiring Parser
type ParserFactory struct {
	d   map[string]*parserCache
	g   map[string]*gotoCache
	opt *parseFactoryOptions

	C  api.FieldDefinitionsClient
	Gc api.GoToServiceClient

	mu     sync.RWMutex
	gotoMu sync.RWMutex
}

func NewParserFactory(c api.FieldDefinitionsClient, gc api.GoToServiceClient, opts ...ParseFactoryOption) *ParserFactory {
	opt := &parseFactoryOptions{ttl: time.Minute}
	for _, fn := range opts {
		fn(opt)
	}

	return &ParserFactory{
		C:   c,
		Gc:  gc,
		opt: opt,
		d:   make(map[string]*parserCache, 20),
		g:   make(map[string]*gotoCache, 20),
	}
}

// 构建带有环境信息的缓存key
func buildEnvCacheKey(ctx context.Context, key string) string {
	appID, env := denv.EnvFromIncomingContext(ctx)
	if appID == "" || env == "" {
		appID, env = denv.EnvFromOutgoingContext(ctx)
		if appID == "" || env == "" {
			return key
		}
	}
	return appID + "_" + env + "_" + key
}

// 带环境信息获取缓存值
func (pfo *ParserFactory) getCacheValueWithEnv(ctx context.Context, id string) (*parserCache, bool) {
	key := buildEnvCacheKey(ctx, id)
	v, ok := pfo.d[key]
	return v, ok
}

// 带环境信息设置缓存值
func (pfo *ParserFactory) setCacheValueWithEnv(ctx context.Context, id string, v *parserCache) {
	key := buildEnvCacheKey(ctx, id)
	pfo.d[key] = v
}

func (pfo *ParserFactory) Get(ctx context.Context, id string) (*Parser, error) {
	now := time.Now()

	pfo.mu.RLock()
	if v, ok := pfo.getCacheValueWithEnv(ctx, id); ok && now.Before(v.e) {
		pfo.mu.RUnlock()
		return v.Parser, nil
	}

	pfo.mu.RUnlock()

	v, err := pfo.C.FindFieldsDefinition(ctx, &api.FindFieldsDefinitionRequest{Id: id})
	if err != nil {
		return nil, err
	}

	pv := NewParser(v)

	pfo.mu.Lock()
	{
		pfo.setCacheValueWithEnv(ctx, id, &parserCache{
			Parser: pv,
			e:      now.Add(pfo.opt.ttl),
		})
	}
	pfo.mu.Unlock()

	return pv, nil
}

// 带环境信息获取goto缓存值
func (pfo *ParserFactory) getGotoCacheValueWithEnv(ctx context.Context, id string) (*gotoCache, bool) {
	key := buildEnvCacheKey(ctx, id)
	v, ok := pfo.g[key]
	return v, ok
}

// 带环境信息goto设置缓存值
func (pfo *ParserFactory) setGotoCacheValueWithEnv(ctx context.Context, id string, v *gotoCache) {
	key := buildEnvCacheKey(ctx, id)
	pfo.g[key] = v
}

func (pfo *ParserFactory) GetGotoParam(ctx context.Context, id string) (*GotoParam, error) {
	now := time.Now()

	pfo.gotoMu.RLock()
	if v, ok := pfo.getGotoCacheValueWithEnv(ctx, id); ok && now.Before(v.e) {
		pfo.gotoMu.RUnlock()
		return v.GotoParam, nil
	}

	pfo.gotoMu.RUnlock()

	v, err := pfo.Gc.Get(ctx, &api.GoToGetRequest{Id: id})
	if err != nil {
		return nil, err
	}

	gp := NewGotoParam(v)

	pfo.gotoMu.Lock()
	{
		pfo.setGotoCacheValueWithEnv(ctx, id, &gotoCache{
			GotoParam: gp,
			e:         now.Add(pfo.opt.ttl),
		})
	}
	pfo.gotoMu.Unlock()

	return gp, nil
}

func (pfo *ParserFactory) MGetGotoParam(ctx context.Context, ids []string) ([]*GotoParam, error) {
	now := time.Now()
	res := []*GotoParam{}
	needdbids := []string{}
	pfo.gotoMu.RLock()

	for _, id := range ids {
		if v, ok := pfo.getGotoCacheValueWithEnv(ctx, id); ok && now.Before(v.e) {
			res = append(res, v.GotoParam)
		} else {
			needdbids = append(needdbids, id)
		}
	}
	pfo.gotoMu.RUnlock()
	if len(needdbids) == 0 {
		return res, nil
	}
	pfo.gotoMu.Lock()
	defer pfo.gotoMu.Unlock()

	gotos, err := pfo.Gc.MultiGet(ctx, &api.GoToMultiGetRequest{
		Id: needdbids,
	})
	if err != nil {
		return nil, err
	}

	for _, v := range gotos.Entities {
		gp := NewGotoParam(v)
		// 避免缓存同时失效
		randn := rand.New(rand.NewSource(time.Now().UnixNano()))
		randomNum := randn.Intn(int(pfo.opt.ttl.Seconds() / 2))
		ttl := now.Add(pfo.opt.ttl).Add(time.Duration(randomNum) * time.Second)

		pfo.setGotoCacheValueWithEnv(ctx, v.Id, &gotoCache{
			GotoParam: gp,
			e:         ttl,
		})

		res = append(res, gp)
	}

	return res, nil
}
func (pfo *ParserFactory) MGet(ctx context.Context, IDs []string) (map[string]*Parser, error) {
	res := make(map[string]*Parser, len(IDs))

	notFound := make([]string, 0, len(IDs))
	now := time.Now()

	pfo.mu.RLock()
	for _, id := range IDs {
		if v, ok := pfo.getCacheValueWithEnv(ctx, id); ok && now.Before(v.e) {
			res[id] = v.Parser
		} else {
			notFound = append(notFound, id)
		}
	}
	pfo.mu.RUnlock()
	if len(notFound) == 0 {
		return res, nil
	}

	fs, err := pfo.C.FindFieldsDefinitionByIDs(ctx, &api.FindFieldsDefinitionByIDsRequest{Id: notFound})
	if err != nil {
		return nil, err
	}

	pfo.mu.Lock()
	for _, v := range fs.Entities {
		pv := NewParser(v)
		res[v.Id] = pv
		pfo.setCacheValueWithEnv(ctx, v.Id, &parserCache{
			Parser: pv,
			e:      now.Add(pfo.opt.ttl),
		})
	}
	pfo.mu.Unlock()

	return res, nil
}
