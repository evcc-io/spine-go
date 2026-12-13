package model

// BillListDataType

var _ Updater = (*BillListDataType)(nil)

func (r *BillListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.BillData, newList, func(l *BillListDataType) []BillDataType { return l.BillData }, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// BillConstraintsListDataType

var _ Updater = (*BillConstraintsListDataType)(nil)

func (r *BillConstraintsListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.BillConstraintsData, newList, func(l *BillConstraintsListDataType) []BillConstraintsDataType { return l.BillConstraintsData }, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// BillDescriptionListDataType

var _ Updater = (*BillDescriptionListDataType)(nil)

func (r *BillDescriptionListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.BillDescriptionData, newList, func(l *BillDescriptionListDataType) []BillDescriptionDataType { return l.BillDescriptionData }, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}
