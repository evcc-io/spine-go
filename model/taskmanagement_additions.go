package model

// TaskManagementJobListDataType

var _ Updater = (*TaskManagementJobListDataType)(nil)

func (r *TaskManagementJobListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.TaskManagementJobData, newList, func(l *TaskManagementJobListDataType) []TaskManagementJobDataType { return l.TaskManagementJobData }, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// TaskManagementJobRelationListDataType

var _ Updater = (*TaskManagementJobRelationListDataType)(nil)

func (r *TaskManagementJobRelationListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.TaskManagementJobRelationData, newList, func(l *TaskManagementJobRelationListDataType) []TaskManagementJobRelationDataType {
		return l.TaskManagementJobRelationData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// TaskManagementJobDescriptionListDataType

var _ Updater = (*TaskManagementJobDescriptionListDataType)(nil)

func (r *TaskManagementJobDescriptionListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.TaskManagementJobDescriptionData, newList, func(l *TaskManagementJobDescriptionListDataType) []TaskManagementJobDescriptionDataType {
		return l.TaskManagementJobDescriptionData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}
