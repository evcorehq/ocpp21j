//go:build !functional && !integration

package testutil_test

import (
	"testing"

	"github.com/evcorehq/ocpp21j/internal/testutil"
)

// TestClasses checks that every builder of testutil builds a valid value:
// each one panics if the constructor of its class returns an error.
//
//nolint:funlen,maintidx,revive // One line for each class of ocpp21types.
func TestClasses(t *testing.T) {
	t.Parallel()

	builders := map[string]func(){
		"ACChargingParametersType": func() {
			_ = testutil.ACChargingParametersType()
		},
		"APNType": func() {
			_ = testutil.APNType()
		},
		"AbsolutePriceScheduleType": func() {
			_ = testutil.AbsolutePriceScheduleType()
		},
		"AdditionalInfoType": func() {
			_ = testutil.AdditionalInfoType()
		},
		"AdditionalSelectedServicesType": func() {
			_ = testutil.AdditionalSelectedServicesType()
		},
		"AddressType": func() {
			_ = testutil.AddressType()
		},
		"AuthorizationData": func() {
			_ = testutil.AuthorizationData()
		},
		"BatteryDataType": func() {
			_ = testutil.BatteryDataType()
		},
		"CertificateHashDataChainType": func() {
			_ = testutil.CertificateHashDataChainType()
		},
		"CertificateHashDataType": func() {
			_ = testutil.CertificateHashDataType()
		},
		"CertificateStatusRequestInfoType": func() {
			_ = testutil.CertificateStatusRequestInfoType()
		},
		"CertificateStatusType": func() {
			_ = testutil.CertificateStatusType()
		},
		"ChargingLimitType": func() {
			_ = testutil.ChargingLimitType()
		},
		"ChargingNeedsType": func() {
			_ = testutil.ChargingNeedsType()
		},
		"ChargingPeriodType": func() {
			_ = testutil.ChargingPeriodType()
		},
		"ChargingProfileCriterionType": func() {
			_ = testutil.ChargingProfileCriterionType()
		},
		"ChargingProfileType": func() {
			_ = testutil.ChargingProfileType()
		},
		"ChargingSchedulePeriodType": func() {
			_ = testutil.ChargingSchedulePeriodType()
		},
		"ChargingScheduleType": func() {
			_ = testutil.ChargingScheduleType()
		},
		"ChargingScheduleUpdateType": func() {
			_ = testutil.ChargingScheduleUpdateType()
		},
		"ChargingStationType": func() {
			_ = testutil.ChargingStationType()
		},
		"ClearChargingProfileType": func() {
			_ = testutil.ClearChargingProfileType()
		},
		"ClearMonitoringResultType": func() {
			_ = testutil.ClearMonitoringResultType()
		},
		"ClearTariffsResultType": func() {
			_ = testutil.ClearTariffsResultType()
		},
		"ComponentType": func() {
			_ = testutil.ComponentType()
		},
		"ComponentVariableType": func() {
			_ = testutil.ComponentVariableType()
		},
		"CompositeScheduleType": func() {
			_ = testutil.CompositeScheduleType()
		},
		"ConstantStreamDataType": func() {
			_ = testutil.ConstantStreamDataType()
		},
		"ConsumptionCostType": func() {
			_ = testutil.ConsumptionCostType()
		},
		"CostDetailsType": func() {
			_ = testutil.CostDetailsType()
		},
		"CostDimensionType": func() {
			_ = testutil.CostDimensionType()
		},
		"CostType": func() {
			_ = testutil.CostType()
		},
		"CustomDataType": func() {
			_ = testutil.CustomDataType()
		},
		"DCChargingParametersType": func() {
			_ = testutil.DCChargingParametersType()
		},
		"DERChargingParametersType": func() {
			_ = testutil.DERChargingParametersType()
		},
		"DERCurveGetType": func() {
			_ = testutil.DERCurveGetType()
		},
		"DERCurvePointsType": func() {
			_ = testutil.DERCurvePointsType()
		},
		"DERCurveType": func() {
			_ = testutil.DERCurveType()
		},
		"EVAbsolutePriceScheduleEntryType": func() {
			_ = testutil.EVAbsolutePriceScheduleEntryType()
		},
		"EVAbsolutePriceScheduleType": func() {
			_ = testutil.EVAbsolutePriceScheduleType()
		},
		"EVEnergyOfferType": func() {
			_ = testutil.EVEnergyOfferType()
		},
		"EVPowerScheduleEntryType": func() {
			_ = testutil.EVPowerScheduleEntryType()
		},
		"EVPowerScheduleType": func() {
			_ = testutil.EVPowerScheduleType()
		},
		"EVPriceRuleType": func() {
			_ = testutil.EVPriceRuleType()
		},
		"EVSEType": func() {
			_ = testutil.EVSEType()
		},
		"EnterServiceGetType": func() {
			_ = testutil.EnterServiceGetType()
		},
		"EnterServiceType": func() {
			_ = testutil.EnterServiceType()
		},
		"EventDataType": func() {
			_ = testutil.EventDataType()
		},
		"FirmwareType": func() {
			_ = testutil.FirmwareType()
		},
		"FixedPFGetType": func() {
			_ = testutil.FixedPFGetType()
		},
		"FixedPFType": func() {
			_ = testutil.FixedPFType()
		},
		"FixedVarGetType": func() {
			_ = testutil.FixedVarGetType()
		},
		"FixedVarType": func() {
			_ = testutil.FixedVarType()
		},
		"FreqDroopGetType": func() {
			_ = testutil.FreqDroopGetType()
		},
		"FreqDroopType": func() {
			_ = testutil.FreqDroopType()
		},
		"GetVariableDataType": func() {
			_ = testutil.GetVariableDataType()
		},
		"GetVariableResultType": func() {
			_ = testutil.GetVariableResultType()
		},
		"GradientGetType": func() {
			_ = testutil.GradientGetType()
		},
		"GradientType": func() {
			_ = testutil.GradientType()
		},
		"HysteresisType": func() {
			_ = testutil.HysteresisType()
		},
		"IdTokenInfoType": func() {
			_ = testutil.IdTokenInfoType()
		},
		"IdTokenType": func() {
			_ = testutil.IdTokenType()
		},
		"LimitAtSoCType": func() {
			_ = testutil.LimitAtSoCType()
		},
		"LimitMaxDischargeGetType": func() {
			_ = testutil.LimitMaxDischargeGetType()
		},
		"LimitMaxDischargeType": func() {
			_ = testutil.LimitMaxDischargeType()
		},
		"LogParametersType": func() {
			_ = testutil.LogParametersType()
		},
		"MessageContentType": func() {
			_ = testutil.MessageContentType()
		},
		"MessageInfoType": func() {
			_ = testutil.MessageInfoType()
		},
		"MeterValueType": func() {
			_ = testutil.MeterValueType()
		},
		"ModemType": func() {
			_ = testutil.ModemType()
		},
		"MonitoringDataType": func() {
			_ = testutil.MonitoringDataType()
		},
		"NetworkConnectionProfileType": func() {
			_ = testutil.NetworkConnectionProfileType()
		},
		"OCSPRequestDataType": func() {
			_ = testutil.OCSPRequestDataType()
		},
		"OverstayRuleListType": func() {
			_ = testutil.OverstayRuleListType()
		},
		"OverstayRuleType": func() {
			_ = testutil.OverstayRuleType()
		},
		"PeriodicEventStreamParamsType": func() {
			_ = testutil.PeriodicEventStreamParamsType()
		},
		"PriceLevelScheduleEntryType": func() {
			_ = testutil.PriceLevelScheduleEntryType()
		},
		"PriceLevelScheduleType": func() {
			_ = testutil.PriceLevelScheduleType()
		},
		"PriceRuleStackType": func() {
			_ = testutil.PriceRuleStackType()
		},
		"PriceRuleType": func() {
			_ = testutil.PriceRuleType()
		},
		"PriceType": func() {
			_ = testutil.PriceType()
		},
		"RationalNumberType": func() {
			_ = testutil.RationalNumberType()
		},
		"ReactivePowerParamsType": func() {
			_ = testutil.ReactivePowerParamsType()
		},
		"RelativeTimeIntervalType": func() {
			_ = testutil.RelativeTimeIntervalType()
		},
		"ReportDataType": func() {
			_ = testutil.ReportDataType()
		},
		"SalesTariffEntryType": func() {
			_ = testutil.SalesTariffEntryType()
		},
		"SalesTariffType": func() {
			_ = testutil.SalesTariffType()
		},
		"SampledValueType": func() {
			_ = testutil.SampledValueType()
		},
		"SetMonitoringDataType": func() {
			_ = testutil.SetMonitoringDataType()
		},
		"SetMonitoringResultType": func() {
			_ = testutil.SetMonitoringResultType()
		},
		"SetVariableDataType": func() {
			_ = testutil.SetVariableDataType()
		},
		"SetVariableResultType": func() {
			_ = testutil.SetVariableResultType()
		},
		"SignedMeterValueType": func() {
			_ = testutil.SignedMeterValueType()
		},
		"StatusInfoType": func() {
			_ = testutil.StatusInfoType()
		},
		"StreamDataElementType": func() {
			_ = testutil.StreamDataElementType()
		},
		"TariffAssignmentType": func() {
			_ = testutil.TariffAssignmentType()
		},
		"TariffConditionsFixedType": func() {
			_ = testutil.TariffConditionsFixedType()
		},
		"TariffConditionsType": func() {
			_ = testutil.TariffConditionsType()
		},
		"TariffEnergyPriceType": func() {
			_ = testutil.TariffEnergyPriceType()
		},
		"TariffEnergyType": func() {
			_ = testutil.TariffEnergyType()
		},
		"TariffFixedPriceType": func() {
			_ = testutil.TariffFixedPriceType()
		},
		"TariffFixedType": func() {
			_ = testutil.TariffFixedType()
		},
		"TariffTimePriceType": func() {
			_ = testutil.TariffTimePriceType()
		},
		"TariffTimeType": func() {
			_ = testutil.TariffTimeType()
		},
		"TariffType": func() {
			_ = testutil.TariffType()
		},
		"TaxRateType": func() {
			_ = testutil.TaxRateType()
		},
		"TaxRuleType": func() {
			_ = testutil.TaxRuleType()
		},
		"TotalCostType": func() {
			_ = testutil.TotalCostType()
		},
		"TotalPriceType": func() {
			_ = testutil.TotalPriceType()
		},
		"TotalUsageType": func() {
			_ = testutil.TotalUsageType()
		},
		"TransactionLimitType": func() {
			_ = testutil.TransactionLimitType()
		},
		"TransactionType": func() {
			_ = testutil.TransactionType()
		},
		"UnitOfMeasureType": func() {
			_ = testutil.UnitOfMeasureType()
		},
		"V2XChargingParametersType": func() {
			_ = testutil.V2XChargingParametersType()
		},
		"V2XFreqWattPointType": func() {
			_ = testutil.V2XFreqWattPointType()
		},
		"V2XSignalWattPointType": func() {
			_ = testutil.V2XSignalWattPointType()
		},
		"VPNType": func() {
			_ = testutil.VPNType()
		},
		"VariableAttributeType": func() {
			_ = testutil.VariableAttributeType()
		},
		"VariableCharacteristicsType": func() {
			_ = testutil.VariableCharacteristicsType()
		},
		"VariableMonitoringType": func() {
			_ = testutil.VariableMonitoringType()
		},
		"VariableType": func() {
			_ = testutil.VariableType()
		},
		"VoltageParamsType": func() {
			_ = testutil.VoltageParamsType()
		},
	}

	for name, build := range builders {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			build()
		})
	}
}
