package dao

import fieldvalue "github.com/pinguo-icc/field-definitions/pkg/fieldvalue2"

type ParseCategoryOptions struct {
	TrackID       *string
	RewritePID    *string
	RewritePeriod *fieldvalue.FieldValue
}

type ParseCategoryOption func(*ParseCategoryOptions)

func TrackID(tkID *string) ParseCategoryOption {
	return func(pco *ParseCategoryOptions) {
		pco.TrackID = tkID
	}
}

func RewritePID(pID *string) ParseCategoryOption {
	return func(pco *ParseCategoryOptions) {
		pco.RewritePID = pID
	}
}

func RewritePeriod(period *fieldvalue.FieldValue) ParseCategoryOption {
	return func(pco *ParseCategoryOptions) {
		pco.RewritePeriod = period
	}
}

type ParseMaterialOptions struct {
	CateID                                 *string
	RewriteMaterialReferences              map[string]*fieldvalue.PackInfo // 老版本处理引用
	TrackIDs                               []string
	RewriteMaterialReferencesAsFieldValues bool
}

type ParseMaterialOption func(*ParseMaterialOptions)

func CateID(cid *string) ParseMaterialOption {
	return func(pmo *ParseMaterialOptions) {
		pmo.CateID = cid
	}
}

func TrackIDs(tids []string) ParseMaterialOption {
	return func(pmo *ParseMaterialOptions) {
		pmo.TrackIDs = tids
	}
}

func RewriteMaterialReferences(rmr map[string]*fieldvalue.PackInfo) ParseMaterialOption {
	return func(pmo *ParseMaterialOptions) {
		pmo.RewriteMaterialReferences = rmr
	}
}

func RewriteMaterialReferencesAsFieldValues(b bool) ParseMaterialOption {
	return func(pmo *ParseMaterialOptions) {
		pmo.RewriteMaterialReferencesAsFieldValues = b
	}
}
