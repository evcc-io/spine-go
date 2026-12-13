package model

// MessagingListDataType

var _ Updater = (*MessagingListDataType)(nil)

func (r *MessagingListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.MessagingData, newList, func(l *MessagingListDataType) []MessagingDataType { return l.MessagingData }, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}
