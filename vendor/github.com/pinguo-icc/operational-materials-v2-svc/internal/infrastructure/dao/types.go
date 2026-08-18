package dao

import (
	"fmt"

	"github.com/pinguo-icc/field-definitions/api"
	"github.com/pinguo-icc/go-base/v2/ierr"
	"github.com/pinguo-icc/kratos-library/v2/version"
)

var LocalizeAttributeFilterTypeEnum = struct {
	Include string
	Exclude string
}{
	"include",
	"exclude",
}

var PlatformEnum = struct {
	IOS     Platform
	Android Platform
}{
	"iOS",
	"Android",
}

type FileStorageInfo struct {
	URI       string
	IsPrivate bool
}

type Platform string

func (s Platform) String() string {
	return string(s)
}

type IEntityWithCustomFields interface {
	GetCustomAttributes() []*CustomAttribute
	GetLocalizeAttributes() []*LocalizeAttribute
	GetSystemAttributes() []*CustomAttribute
	GetTypeID() string
}

type FieldType string

func (s FieldType) String() string {
	return string(s)
}

const (
	FieldTypeText          FieldType = "Text"
	FieldTypeNumber        FieldType = "Number"
	FieldTypeNumberRange   FieldType = "NumberRange"
	FieldTypeDatetime      FieldType = "Datetime"
	FieldTypeDatetimeRange FieldType = "DatetimeRange"
	FieldTypeEnumeration   FieldType = "Enumeration"
	FieldTypeFile          FieldType = "File"
	FieldTypeImage         FieldType = "Image"
	FieldTypeVideo         FieldType = "Video"
	FieldTypeReference     FieldType = "Reference"
	FieldTypeVersion       FieldType = "Version"
	FieldTypeNameAndValues FieldType = "NameAndValues"
	FieldTypeTag           FieldType = "Tag"
	FieldTypeNumberInt     FieldType = "NumberInt"
	FieldTypeNumberFloat   FieldType = "NumberFloat"
	FieldTypeColor         FieldType = "Color"
)

var FieldTypeEnum = struct {
	Text          FieldType
	Number        FieldType
	NumberRange   FieldType
	Datetime      FieldType
	Enumeration   FieldType
	File          FieldType
	Image         FieldType
	Video         FieldType
	Reference     FieldType
	Version       FieldType
	NameAndValues FieldType
	Tag           FieldType
	NumberInt     FieldType
	NumberFloat   FieldType
	Color         FieldType
}{
	FieldTypeText,
	FieldTypeNumber,
	FieldTypeNumberRange,
	FieldTypeDatetime,
	FieldTypeEnumeration,
	FieldTypeFile,
	FieldTypeImage,
	FieldTypeVideo,
	FieldTypeReference,
	FieldTypeVersion,
	FieldTypeNameAndValues,
	FieldTypeTag,
	FieldTypeNumberInt,
	FieldTypeNumberFloat,
	FieldTypeText,
}

// RequiredError 必填字段没填错误
var RequiredError = func(fd *Attribute) error {
	msg := fmt.Sprintf("字段'%s'(%s)不能为空", fd.Name, fd.Code)

	return ierr.InvalidArgument(msg, msg)
}

type ClientCompatibility = version.ClientVersion

type CustomAttribute struct {
	Value     *FieldValue `bson:"value"`
	Code      string      `bson:"code"`
	FieldType FieldType   `bson:"fieldType"`
}

func (s *CustomAttribute) IsReference() bool {
	return s.FieldType == FieldTypeReference
}

func (s *CustomAttribute) GetValue() interface{} {
	switch s.FieldType {
	case FieldTypeText:
		return s.Value.TextValue.Value
	case FieldTypeNumber:
		return s.Value.NumberValue.Value
	case FieldTypeNumberRange:
		return s.Value.NumberRangeValue.Value
	case FieldTypeDatetime, FieldTypeDatetimeRange:
		return s.Value.DateTimeValue.Value
	case FieldTypeEnumeration:
		return s.Value.EnumValue.Value
	case FieldTypeFile:
		return s.Value.FileValue
	case FieldTypeImage:
		return s.Value.ImageValue
	case FieldTypeVideo:
		return s.Value.VideoValue
	case FieldTypeReference:
		return s.Value.ReferenceValue
	case FieldTypeVersion:
		return s.Value.VersionValue
	case FieldTypeNameAndValues:
		return s.Value.NameAndValuesValue
	case FieldTypeTag:
		return s.Value.TagValue
	case FieldTypeNumberInt:
		return s.Value.NumberIntValue
	case FieldTypeNumberFloat:
		return s.Value.NumberFloatValue
	case FieldTypeColor:
		return s.Value.ColorValue
	}
	return nil
}

func (s *CustomAttribute) GetStorageInfo() *FileStorageInfo {
	switch s.FieldType {
	case FieldTypeFile:
		return &FileStorageInfo{URI: s.Value.FileValue.URI, IsPrivate: s.Value.FileValue.IsPrivate}
	case FieldTypeImage:
		return &FileStorageInfo{URI: s.Value.ImageValue.URI, IsPrivate: s.Value.ImageValue.IsPrivate}
	case FieldTypeVideo:
		return &FileStorageInfo{URI: s.Value.VideoValue.URI, IsPrivate: s.Value.VideoValue.IsPrivate}
	}

	return nil
}

type LocalizeAttributeFilter struct {
	Name   string   `bson:"name"`
	Type   string   `bson:"type"`
	Values []string `bson:"values"`
}

type LocalizeAttribute struct {
	SystemAttributes []*CustomAttribute `bson:"systemAttributes"`
	CustomAttributes []*CustomAttribute `bson:"customAttributes"`
}

// FieldValue 字段值
type FieldValue struct {
	TextValue          *TextValue          `bson:"textValue,omitempty" json:"txt,omitempty"`
	NumberValue        *NumberValue        `bson:"numberValue,omitempty" json:"num,omitempty"`
	NumberRangeValue   *NumberRangeValue   `bson:"numberRangeValue,omitempty" json:"numRange,omitempty"`
	DateTimeValue      *DateTimeValue      `bson:"dateTimeValue,omitempty" json:"date,omitempty"`
	EnumValue          *EnumValue          `bson:"enumValue,omitempty" json:"enum,omitempty"`
	FileValue          *FileValue          `bson:"fileValue,omitempty" json:"file,omitempty"`
	ImageValue         *ImageValue         `bson:"imageValue,omitempty" json:"image,omitempty"`
	VideoValue         *VideoValue         `bson:"videoValue,omitempty" json:"video,omitempty"`
	ReferenceValue     *ReferenceValue     `bson:"referenceValue,omitempty" json:"ref,omitempty"`
	NumberFloatValue   *NumberFloatValue   `bson:"numberFloat,omitempty" json:"float,omitempty"`
	VersionValue       *VersionValue       `bson:"versionValue,omitempty" json:"ver,omitempty"`
	TagValue           *TagValue           `bson:"tagValue,omitempty" json:"tag,omitempty"`
	NumberIntValue     *NumberIntValue     `bson:"numberInt,omitempty" json:"int,omitempty"`
	ColorValue         *ColorValue         `bson:"colorValue,omitempty" json:"color,omitempty"`
	NameAndValuesValue NameAndValuesValues `bson:"nameAndValuesValue,omitempty" json:"kv,omitempty"`
}

// NumberRangeValue 数值范围
type NumberRangeValue struct {
	Value []float64 `bson:"value"`
}

// TextValue 文本值
type TextValue struct {
	Value string `bson:"value"`
}

// NumberValue 数字值
type NumberValue struct {
	Value float64 `bson:"value"`
}

func (s *NumberValue) Validate(fd *api.Field) error {
	return nil
}

// DateTimeValue 日期时间, 为2元素的数组
type DateTimeValue struct {
	Value []int64 `bson:"value"`
}

// EnumValue 枚举值
type EnumValue struct {
	Value []string `bson:"value"`
}

func (s *EnumValue) Validate(fd *Attribute) error {
	if fd.IsRequired && len(s.Value) == 0 {
		return RequiredError(fd)
	}
	return nil
}

// FileValue 文件
type FileValue struct {
	URI       string `bson:"uri"`
	Suffix    string `bson:"suffix"`
	Size      int64  `bson:"size"`
	IsPrivate bool   `bson:"isPrivate"`
}

// VideoValue 视频
type VideoValue struct {
	Screenshot *ImageValue `bson:"screenshot"`
	FileValue  `bson:",inline" json:",inline"`
	Width      int64 `bson:"width"`
	Height     int64 `bson:"height"`
}

// ImageValue 图片
type ImageValue struct {
	FileValue `bson:",inline" json:",inline"`
	Width     int64 `bson:"width"`
	Height    int64 `bson:"height"`
}

// ReferenceValue 引用
type ReferenceValue struct {
	PackInfo map[string]*FileValue `bson:"packInfo"`
	PkgUrl   string                `bson:"pkgUrl"`
	Value    []string              `bson:"value"`
}

// VersionValue [platform]*ClientCompatibility
type VersionValue map[string]*ClientCompatibility

func (s *VersionValue) Map() map[string]*ClientCompatibility {
	return *s
}

func (s *VersionValue) Set(k string, v *ClientCompatibility) {
	m := *s
	m[k] = v
}

// NameAndValuesValue Key=>Values 键值
type NameAndValuesValue struct {
	Name  string   `bson:"name"`
	Value []string `bson:"value"`
}

type NameAndValuesValues []*NameAndValuesValue

type TagValue struct {
	Value []string `bson:"value"`
}

func (s *TagValue) Validate(fd *Attribute) error {
	if fd.IsRequired && len(s.Value) == 0 {
		return RequiredError(fd)
	}
	return nil
}

type NumberIntValue struct {
	Value *int64 `bson:"value"`
}

type NumberFloatValue struct {
	Value *float64 `bson:"value"`
}

type ColorValue struct {
	Value string `bson:"value"`
}

func (s *NumberIntValue) Validate(fd *Attribute) error {
	return nil
}
