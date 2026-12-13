package model

// SubscriptionManagementEntryListDataType

var _ Updater = (*SubscriptionManagementEntryListDataType)(nil)

func (r *SubscriptionManagementEntryListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.SubscriptionManagementEntryData, newList, func(l *SubscriptionManagementEntryListDataType) []SubscriptionManagementEntryDataType {
		return l.SubscriptionManagementEntryData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}
