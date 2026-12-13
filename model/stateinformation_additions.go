package model

// StateInformationListDataType

var _ Updater = (*StateInformationListDataType)(nil)

func (r *StateInformationListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.StateInformationData, newList, func(l *StateInformationListDataType) []StateInformationDataType { return l.StateInformationData }, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}
