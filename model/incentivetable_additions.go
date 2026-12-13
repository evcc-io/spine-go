package model

import "slices"

// The identifiers of the incentive table lists are nested (e.g. tariff.tariffId),
// so the generic UpdateList helper can not be used.

// selects reports whether a selector element matches a value, an unset selector element matches everything
func selects[K comparable](selector, value *K) bool {
	return selector == nil || (value != nil && *value == *selector)
}

// mergeByKey returns a copy of existing with the updates merged into the items of the same key,
// updates without a matching item are appended
func mergeByKey[T any, K comparable](existing, updates []T, key func(*T) *K, merge func(dst, src *T)) []T {
	result := slices.Clone(existing)
	for i := range updates {
		k := key(&updates[i])
		index := slices.IndexFunc(result, func(item T) bool { return k != nil && selects(k, key(&item)) })
		if index < 0 {
			result = append(result, updates[i])
			continue
		}
		merge(&result[index], &updates[i])
	}
	return result
}

// mergeItem returns a copy of dst with the non nil fields of src
func mergeItem[T any](dst, src *T) *T {
	if src == nil {
		return dst
	}
	if dst == nil {
		return src
	}
	merged := *dst
	CopyNonNilDataFromItemToItem(src, &merged)
	return &merged
}

func copyNonNil[T any](dst, src *T) {
	CopyNonNilDataFromItemToItem(src, dst)
}

// IncentiveTableDataType

var _ Updater = (*IncentiveTableDataType)(nil)

func (r *IncentiveTableDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	var newData []IncentiveTableType
	if newList != nil {
		newData = newList.(*IncentiveTableDataType).IncentiveTable
	}

	data := r.IncentiveTable
	switch {
	case filterPartial == nil && filterDelete == nil:
		data = nil
	case filterDelete != nil:
		// only whole tables can be deleted
		selector := filterDelete.IncentiveTableDataSelectors
		if filterDelete.IncentiveTableDataElements != nil || (selector != nil && selector.Tariff != nil && selector.Tariff.ActiveTierId != nil) {
			return nil, false
		}
		data = slices.DeleteFunc(slices.Clone(data), func(item IncentiveTableType) bool {
			return selector == nil || selector.Tariff == nil || selects(selector.Tariff.TariffId, tariffId(&item))
		})
	}

	data = mergeByKey(data, newData, tariffId, func(dst, src *IncentiveTableType) {
		dst.Tariff = mergeItem(dst.Tariff, src.Tariff)
		dst.IncentiveSlot = mergeByKey(dst.IncentiveSlot, src.IncentiveSlot, timeSlotId, func(dst, src *IncentiveTableIncentiveSlotType) {
			dst.TimeInterval = mergeItem(dst.TimeInterval, src.TimeInterval)
			dst.Tier = mergeByKey(dst.Tier, src.Tier, tierId, func(dst, src *IncentiveTableTierType) {
				dst.Tier = mergeItem(dst.Tier, src.Tier)
				dst.Boundary = mergeByKey(dst.Boundary, src.Boundary, func(item *TierBoundaryDataType) *TierBoundaryIdType { return item.BoundaryId }, copyNonNil)
				dst.Incentive = mergeByKey(dst.Incentive, src.Incentive, func(item *IncentiveDataType) *IncentiveIdType { return item.IncentiveId }, copyNonNil)
			})
		})
	})

	if persist {
		r.IncentiveTable = data
	}

	return data, true
}

func tariffId(item *IncentiveTableType) *TariffIdType {
	if item.Tariff == nil {
		return nil
	}
	return item.Tariff.TariffId
}

func timeSlotId(item *IncentiveTableIncentiveSlotType) *TimeSlotIdType {
	if item.TimeInterval == nil {
		return nil
	}
	return item.TimeInterval.TimeSlotId
}

func tierId(item *IncentiveTableTierType) *TierIdType {
	if item.Tier == nil {
		return nil
	}
	return item.Tier.TierId
}

// IncentiveTableDescriptionDataType

var _ Updater = (*IncentiveTableDescriptionDataType)(nil)

func (r *IncentiveTableDescriptionDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	var newData []IncentiveTableDescriptionType
	if newList != nil {
		newData = newList.(*IncentiveTableDescriptionDataType).IncentiveTableDescription
	}

	data := r.IncentiveTableDescription
	switch {
	case filterPartial == nil && filterDelete == nil:
		data = nil
	case filterDelete != nil:
		// only whole descriptions can be deleted
		if filterDelete.IncentiveTableDescriptionDataElements != nil {
			return nil, false
		}
		var selector TariffDescriptionListDataSelectorsType
		if s := filterDelete.IncentiveTableDescriptionDataSelectors; s != nil && s.TariffDescription != nil {
			selector = *s.TariffDescription
		}
		data = slices.DeleteFunc(slices.Clone(data), func(item IncentiveTableDescriptionType) bool {
			td := item.TariffDescription
			if td == nil {
				td = &TariffDescriptionDataType{}
			}
			return selects(selector.TariffId, td.TariffId) && selects(selector.CommodityId, td.CommodityId) &&
				selects(selector.MeasurementId, td.MeasurementId) && selects(selector.ScopeType, td.ScopeType)
		})
	}

	data = mergeByKey(data, newData, func(item *IncentiveTableDescriptionType) *TariffIdType {
		if item.TariffDescription == nil {
			return nil
		}
		return item.TariffDescription.TariffId
	}, func(dst, src *IncentiveTableDescriptionType) {
		dst.TariffDescription = mergeItem(dst.TariffDescription, src.TariffDescription)
		dst.Tier = mergeByKey(dst.Tier, src.Tier, func(item *IncentiveTableDescriptionTierType) *TierIdType {
			if item.TierDescription == nil {
				return nil
			}
			return item.TierDescription.TierId
		}, func(dst, src *IncentiveTableDescriptionTierType) {
			dst.TierDescription = mergeItem(dst.TierDescription, src.TierDescription)
			dst.BoundaryDescription = mergeByKey(dst.BoundaryDescription, src.BoundaryDescription, func(item *TierBoundaryDescriptionDataType) *TierBoundaryIdType { return item.BoundaryId }, copyNonNil)
			dst.IncentiveDescription = mergeByKey(dst.IncentiveDescription, src.IncentiveDescription, func(item *IncentiveDescriptionDataType) *IncentiveIdType { return item.IncentiveId }, copyNonNil)
		})
	})

	if persist {
		r.IncentiveTableDescription = data
	}

	return data, true
}
