package model

// SpecificationVersionListDataType

var _ Updater = (*SpecificationVersionListDataType)(nil)

func (r *SpecificationVersionListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.SpecificationVersionData, newList, func(l *SpecificationVersionListDataType) []SpecificationVersionDataType {
		return l.SpecificationVersionData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}
