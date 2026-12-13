package model

// BindingManagementEntryListDataType

var _ Updater = (*BindingManagementEntryListDataType)(nil)

func (r *BindingManagementEntryListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.BindingManagementEntryData, newList, func(l *BindingManagementEntryListDataType) []BindingManagementEntryDataType {
		return l.BindingManagementEntryData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}
