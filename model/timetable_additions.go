package model

// TimeTableListDataType

var _ Updater = (*TimeTableListDataType)(nil)

func (r *TimeTableListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.TimeTableData, newList, func(l *TimeTableListDataType) []TimeTableDataType { return l.TimeTableData }, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// TimeTableConstraintsListDataType

var _ Updater = (*TimeTableConstraintsListDataType)(nil)

func (r *TimeTableConstraintsListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.TimeTableConstraintsData, newList, func(l *TimeTableConstraintsListDataType) []TimeTableConstraintsDataType {
		return l.TimeTableConstraintsData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// TimeTableDescriptionListDataType

var _ Updater = (*TimeTableDescriptionListDataType)(nil)

func (r *TimeTableDescriptionListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.TimeTableDescriptionData, newList, func(l *TimeTableDescriptionListDataType) []TimeTableDescriptionDataType {
		return l.TimeTableDescriptionData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}
