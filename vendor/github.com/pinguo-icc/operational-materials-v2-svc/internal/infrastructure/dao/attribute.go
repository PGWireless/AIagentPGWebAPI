package dao

type FieldValueUniqueValidatorFunc func(attr *Attribute, attrVal *CustomAttribute) error

func (f FieldValueUniqueValidatorFunc) Validate(attr *Attribute, attrVal *CustomAttribute) error {
	return f(attr, attrVal)
}

type FieldValueUniqueValidator interface {
	Validate(attr *Attribute, attrVal *CustomAttribute) error
}

func NewFuncValidator(exec func() error) FieldValueUniqueValidatorFunc {
	return FieldValueUniqueValidatorFunc(func(attr *Attribute, attrVal *CustomAttribute) error {
		return exec()
	})
}

type Attribute struct {
	Type           FieldType
	Code           string
	Name           string
	Validators     []FieldValueUniqueValidator
	IsUnique       bool
	IsRequired     bool
	IsSystematized bool
	IsLocalized    bool
}

func (s *Attribute) ValidateValue(attrValue *CustomAttribute, validators ...FieldValueUniqueValidator) error {
	for _, v := range s.Validators {
		e := v.Validate(s, attrValue)
		if e != nil {
			return e
		}
	}
	for _, v := range validators {
		e := v.Validate(s, attrValue)
		if e != nil {
			return e
		}
	}

	return nil
}

func (s *Attribute) AddValidator(fn ...FieldValueUniqueValidator) *Attribute {
	s.Validators = append(s.Validators, fn...)

	return s
}
