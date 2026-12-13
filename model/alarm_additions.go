package model

// AlarmListDataType

var _ Updater = (*AlarmListDataType)(nil)

func (r *AlarmListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.AlarmData, newList, func(l *AlarmListDataType) []AlarmDataType { return l.AlarmData }, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}
