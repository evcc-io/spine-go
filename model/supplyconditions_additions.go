package model

// SupplyConditionListDataType

var _ Updater = (*SupplyConditionListDataType)(nil)

func (r *SupplyConditionListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.SupplyConditionData, newList, func(l *SupplyConditionListDataType) []SupplyConditionDataType { return l.SupplyConditionData }, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// SupplyConditionDescriptionListDataType

var _ Updater = (*SupplyConditionDescriptionListDataType)(nil)

func (r *SupplyConditionDescriptionListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.SupplyConditionDescriptionData, newList, func(l *SupplyConditionDescriptionListDataType) []SupplyConditionDescriptionDataType {
		return l.SupplyConditionDescriptionData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// SupplyConditionThresholdRelationListDataType

var _ Updater = (*SupplyConditionThresholdRelationListDataType)(nil)

func (r *SupplyConditionThresholdRelationListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.SupplyConditionThresholdRelationData, newList, func(l *SupplyConditionThresholdRelationListDataType) []SupplyConditionThresholdRelationDataType {
		return l.SupplyConditionThresholdRelationData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}
