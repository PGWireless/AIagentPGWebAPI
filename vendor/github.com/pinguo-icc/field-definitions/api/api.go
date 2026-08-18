package api

func (x *CustomizedGotoConfig) GetTypeNames() []string {
	ts := make([]string, len(x.EnabledTypes))
	for idx, v := range x.EnabledTypes {
		ts[idx] = CustomizedGotoConfig_Type_name[int32(v)]
	}
	return ts
}
func ParseGoToType(v string) CustomizedGotoConfig_Type {
	if v, ok := CustomizedGotoConfig_Type_value[v]; ok {
		return CustomizedGotoConfig_Type(v)
	}
	return CustomizedGotoConfig_Unknown
}

func (fdwd *FieldsDefinitionWithDefault) GetFieldByCustomizedType(typ int) map[string]*Field {
	fieldType := CustomizedFieldType(typ)
	fsMap := make(map[string]*Field)
	for _, v := range fdwd.Fields {
		if v.CustomizedFieldType == fieldType {
			fsMap[v.Code] = v
		}
	}
	return fsMap

}
func (cfg *FieldsDefinition_Configs) GetStatisticsById(id string) (*Statistic, bool) {
	if cfg == nil || len(cfg.Statistics) == 0 {
		return nil, false
	}

	for i := range cfg.Statistics {
		tmp := cfg.Statistics[i]
		if tmp.Id == id {
			return tmp, true
		}
	}

	return nil, false
}
