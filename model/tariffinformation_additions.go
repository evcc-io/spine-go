package model

// TariffListDataType

var _ Updater = (*TariffListDataType)(nil)

func (r *TariffListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.TariffData, newList, func(l *TariffListDataType) []TariffDataType { return l.TariffData }, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// TariffTierRelationListDataType

var _ Updater = (*TariffTierRelationListDataType)(nil)

func (r *TariffTierRelationListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.TariffTierRelationData, newList, func(l *TariffTierRelationListDataType) []TariffTierRelationDataType { return l.TariffTierRelationData }, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// TariffBoundaryRelationListDataType

var _ Updater = (*TariffBoundaryRelationListDataType)(nil)

func (r *TariffBoundaryRelationListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.TariffBoundaryRelationData, newList, func(l *TariffBoundaryRelationListDataType) []TariffBoundaryRelationDataType {
		return l.TariffBoundaryRelationData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// TariffDescriptionListDataType

var _ Updater = (*TariffDescriptionListDataType)(nil)

func (r *TariffDescriptionListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.TariffDescriptionData, newList, func(l *TariffDescriptionListDataType) []TariffDescriptionDataType { return l.TariffDescriptionData }, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// TierBoundaryListDataType

var _ Updater = (*TierBoundaryListDataType)(nil)

func (r *TierBoundaryListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.TierBoundaryData, newList, func(l *TierBoundaryListDataType) []TierBoundaryDataType { return l.TierBoundaryData }, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// TierBoundaryDescriptionListDataType

var _ Updater = (*TierBoundaryDescriptionListDataType)(nil)

func (r *TierBoundaryDescriptionListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.TierBoundaryDescriptionData, newList, func(l *TierBoundaryDescriptionListDataType) []TierBoundaryDescriptionDataType {
		return l.TierBoundaryDescriptionData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// CommodityListDataType

var _ Updater = (*CommodityListDataType)(nil)

func (r *CommodityListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.CommodityData, newList, func(l *CommodityListDataType) []CommodityDataType { return l.CommodityData }, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// TierListDataType

var _ Updater = (*TierListDataType)(nil)

func (r *TierListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.TierData, newList, func(l *TierListDataType) []TierDataType { return l.TierData }, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// TierIncentiveRelationListDataType

var _ Updater = (*TierIncentiveRelationListDataType)(nil)

func (r *TierIncentiveRelationListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.TierIncentiveRelationData, newList, func(l *TierIncentiveRelationListDataType) []TierIncentiveRelationDataType {
		return l.TierIncentiveRelationData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// TierDescriptionListDataType

var _ Updater = (*TierDescriptionListDataType)(nil)

func (r *TierDescriptionListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.TierDescriptionData, newList, func(l *TierDescriptionListDataType) []TierDescriptionDataType { return l.TierDescriptionData }, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// IncentiveListDataType

var _ Updater = (*IncentiveListDataType)(nil)

func (r *IncentiveListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.IncentiveData, newList, func(l *IncentiveListDataType) []IncentiveDataType { return l.IncentiveData }, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// IncentiveDescriptionListDataType

var _ Updater = (*IncentiveDescriptionListDataType)(nil)

func (r *IncentiveDescriptionListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.IncentiveDescriptionData, newList, func(l *IncentiveDescriptionListDataType) []IncentiveDescriptionDataType {
		return l.IncentiveDescriptionData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}
