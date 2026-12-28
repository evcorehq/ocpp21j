# testutil

```go
import "github.com/evcorehq/ocpp21j/internal/testutil"
```

Only this module can import this package.

Package testutil builds valid values of ocpp21types for the tests of ocpp21j.
Each function panics if the build fails, because that means a broken test, not a
broken payload. Its builders follow those of ocpp21messages.

It is internal, so it is not part of the public API. Examples must not use it: a
reader of pkg.go.dev cannot import it.

## Reference

| Name | What it is |
| --- | --- |
| [`ACChargingParametersType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#ACChargingParametersType) | ACChargingParametersType returns a valid ACChargingParametersType with its required fields. |
| [`APNType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#APNType) | APNType returns a valid APNType with its required fields. |
| [`AbsolutePriceScheduleType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#AbsolutePriceScheduleType) | AbsolutePriceScheduleType returns a valid AbsolutePriceScheduleType with its required fields. |
| [`AdditionalInfoType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#AdditionalInfoType) | AdditionalInfoType returns a valid AdditionalInfoType with its required fields. |
| [`AdditionalSelectedServicesType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#AdditionalSelectedServicesType) | AdditionalSelectedServicesType returns a valid AdditionalSelectedServicesType with its required fields. |
| [`AddressType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#AddressType) | AddressType returns a valid AddressType with its required fields. |
| [`AuthorizationData`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#AuthorizationData) |  |
| [`BatteryDataType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#BatteryDataType) | BatteryDataType returns a valid BatteryDataType with its required fields. |
| [`Build`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#Build) | Build returns a function that builds a message from the fields that fields returns, and returns the error of build. |
| [`CertificateHashDataChainType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#CertificateHashDataChainType) | CertificateHashDataChainType returns a valid CertificateHashDataChainType with its required fields. |
| [`CertificateHashDataType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#CertificateHashDataType) | CertificateHashDataType returns a valid CertificateHashDataType with its required fields. |
| [`CertificateStatusRequestInfoType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#CertificateStatusRequestInfoType) | CertificateStatusRequestInfoType returns a valid CertificateStatusRequestInfoType with its required fields. |
| [`CertificateStatusType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#CertificateStatusType) | CertificateStatusType returns a valid CertificateStatusType with its required fields. |
| [`ChargingLimitType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#ChargingLimitType) | ChargingLimitType returns a valid ChargingLimitType with its required fields. |
| [`ChargingNeedsType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#ChargingNeedsType) | ChargingNeedsType returns a valid ChargingNeedsType with its required fields. |
| [`ChargingPeriodType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#ChargingPeriodType) | ChargingPeriodType returns a valid ChargingPeriodType with its required fields. |
| [`ChargingProfileCriterionType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#ChargingProfileCriterionType) | ChargingProfileCriterionType returns a valid ChargingProfileCriterionType with its required fields. |
| [`ChargingProfileType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#ChargingProfileType) | ChargingProfileType returns a valid ChargingProfileType with its required fields. |
| [`ChargingSchedulePeriodType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#ChargingSchedulePeriodType) | ChargingSchedulePeriodType returns a valid ChargingSchedulePeriodType with its required fields. |
| [`ChargingScheduleType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#ChargingScheduleType) | ChargingScheduleType returns a valid ChargingScheduleType with its required fields. |
| [`ChargingScheduleUpdateType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#ChargingScheduleUpdateType) | ChargingScheduleUpdateType returns a valid ChargingScheduleUpdateType with its required fields. |
| [`ChargingStationType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#ChargingStationType) | ChargingStationType returns a valid ChargingStationType with its required fields. |
| [`ClearChargingProfileType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#ClearChargingProfileType) | ClearChargingProfileType returns a valid ClearChargingProfileType with its required fields. |
| [`ClearMonitoringResultType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#ClearMonitoringResultType) | ClearMonitoringResultType returns a valid ClearMonitoringResultType with its required fields. |
| [`ClearTariffsResultType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#ClearTariffsResultType) | ClearTariffsResultType returns a valid ClearTariffsResultType with its required fields. |
| [`ComponentType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#ComponentType) | ComponentType returns a valid ComponentType with its required fields. |
| [`ComponentVariableType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#ComponentVariableType) | ComponentVariableType returns a valid ComponentVariableType with its required fields. |
| [`CompositeScheduleType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#CompositeScheduleType) | CompositeScheduleType returns a valid CompositeScheduleType with its required fields. |
| [`ConstantStreamDataType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#ConstantStreamDataType) | ConstantStreamDataType returns a valid ConstantStreamDataType with its required fields. |
| [`ConsumptionCostType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#ConsumptionCostType) | ConsumptionCostType returns a valid ConsumptionCostType with its required fields. |
| [`CostDetailsType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#CostDetailsType) | CostDetailsType returns a valid CostDetailsType with its required fields. |
| [`CostDimensionType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#CostDimensionType) | CostDimensionType returns a valid CostDimensionType with its required fields. |
| [`CostType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#CostType) | CostType returns a valid CostType with its required fields. |
| [`CustomDataType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#CustomDataType) | CustomDataType returns a valid CustomDataType with its required fields. |
| [`DCChargingParametersType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#DCChargingParametersType) | DCChargingParametersType returns a valid DCChargingParametersType with its required fields. |
| [`DERChargingParametersType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#DERChargingParametersType) | DERChargingParametersType returns a valid DERChargingParametersType with its required fields. |
| [`DERCurveGetType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#DERCurveGetType) | DERCurveGetType returns a valid DERCurveGetType with its required fields. |
| [`DERCurvePointsType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#DERCurvePointsType) | DERCurvePointsType returns a valid DERCurvePointsType with its required fields. |
| [`DERCurveType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#DERCurveType) | DERCurveType returns a valid DERCurveType with its required fields. |
| [`DateTime`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#DateTime) | DateTime returns a valid DateTime. |
| [`Decimal`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#Decimal) | Decimal returns a valid Decimal. |
| [`EVAbsolutePriceScheduleEntryType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#EVAbsolutePriceScheduleEntryType) | EVAbsolutePriceScheduleEntryType returns a valid EVAbsolutePriceScheduleEntryType with its required fields. |
| [`EVAbsolutePriceScheduleType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#EVAbsolutePriceScheduleType) | EVAbsolutePriceScheduleType returns a valid EVAbsolutePriceScheduleType with its required fields. |
| [`EVEnergyOfferType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#EVEnergyOfferType) | EVEnergyOfferType returns a valid EVEnergyOfferType with its required fields. |
| [`EVPowerScheduleEntryType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#EVPowerScheduleEntryType) | EVPowerScheduleEntryType returns a valid EVPowerScheduleEntryType with its required fields. |
| [`EVPowerScheduleType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#EVPowerScheduleType) | EVPowerScheduleType returns a valid EVPowerScheduleType with its required fields. |
| [`EVPriceRuleType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#EVPriceRuleType) | EVPriceRuleType returns a valid EVPriceRuleType with its required fields. |
| [`EVSEType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#EVSEType) | EVSEType returns a valid EVSEType with its required fields. |
| [`EnterServiceGetType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#EnterServiceGetType) | EnterServiceGetType returns a valid EnterServiceGetType with its required fields. |
| [`EnterServiceType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#EnterServiceType) | EnterServiceType returns a valid EnterServiceType with its required fields. |
| [`EventDataType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#EventDataType) | EventDataType returns a valid EventDataType with its required fields. |
| [`FirmwareType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#FirmwareType) | FirmwareType returns a valid FirmwareType with its required fields. |
| [`FixedPFGetType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#FixedPFGetType) | FixedPFGetType returns a valid FixedPFGetType with its required fields. |
| [`FixedPFType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#FixedPFType) | FixedPFType returns a valid FixedPFType with its required fields. |
| [`FixedVarGetType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#FixedVarGetType) | FixedVarGetType returns a valid FixedVarGetType with its required fields. |
| [`FixedVarType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#FixedVarType) | FixedVarType returns a valid FixedVarType with its required fields. |
| [`FreqDroopGetType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#FreqDroopGetType) | FreqDroopGetType returns a valid FreqDroopGetType with its required fields. |
| [`FreqDroopType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#FreqDroopType) | FreqDroopType returns a valid FreqDroopType with its required fields. |
| [`GetVariableDataType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#GetVariableDataType) | GetVariableDataType returns a valid GetVariableDataType with its required fields. |
| [`GetVariableResultType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#GetVariableResultType) | GetVariableResultType returns a valid GetVariableResultType with its required fields. |
| [`GradientGetType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#GradientGetType) | GradientGetType returns a valid GradientGetType with its required fields. |
| [`GradientType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#GradientType) | GradientType returns a valid GradientType with its required fields. |
| [`HysteresisType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#HysteresisType) | HysteresisType returns a valid HysteresisType with its required fields. |
| [`IdTokenInfoType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#IdTokenInfoType) | IdTokenInfoType returns a valid IdTokenInfoType with its required fields. |
| [`IdTokenType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#IdTokenType) | IdTokenType returns a valid IdTokenType with its required fields. |
| [`Identifier128`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#Identifier128) | Identifier128 returns a valid IdentifierString128. |
| [`Identifier20`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#Identifier20) | Identifier20 returns a valid IdentifierString20. |
| [`Identifier255`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#Identifier255) | Identifier255 returns a valid IdentifierString255. |
| [`Identifier32`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#Identifier32) | Identifier32 returns a valid IdentifierString32. |
| [`Identifier36`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#Identifier36) | Identifier36 returns a valid IdentifierString36. |
| [`Identifier40`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#Identifier40) | Identifier40 returns a valid IdentifierString40. |
| [`Identifier50`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#Identifier50) | Identifier50 returns a valid IdentifierString50. |
| [`Identifier6`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#Identifier6) | Identifier6 returns a valid IdentifierString6. |
| [`Integer`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#Integer) | Integer returns the Integer for value. |
| [`LimitAtSoCType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#LimitAtSoCType) | LimitAtSoCType returns a valid LimitAtSoCType with its required fields. |
| [`LimitMaxDischargeGetType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#LimitMaxDischargeGetType) | LimitMaxDischargeGetType returns a valid LimitMaxDischargeGetType with its required fields. |
| [`LimitMaxDischargeType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#LimitMaxDischargeType) | LimitMaxDischargeType returns a valid LimitMaxDischargeType with its required fields. |
| [`LogParametersType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#LogParametersType) | LogParametersType returns a valid LogParametersType with its required fields. |
| [`MessageContentType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#MessageContentType) | MessageContentType returns a valid MessageContentType with its required fields. |
| [`MessageInfoType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#MessageInfoType) | MessageInfoType returns a valid MessageInfoType with its required fields. |
| [`MeterValueType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#MeterValueType) | MeterValueType returns a valid MeterValueType with its required fields. |
| [`ModemType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#ModemType) | ModemType returns a valid ModemType with its required fields. |
| [`MonitoringDataType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#MonitoringDataType) | MonitoringDataType returns a valid MonitoringDataType with its required fields. |
| [`NetworkConnectionProfileType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#NetworkConnectionProfileType) | NetworkConnectionProfileType returns a valid NetworkConnectionProfileType with its required fields. |
| [`NoError`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#NoError) | NoError adapts a constructor that cannot fail, such as heartbeat.NewRequest, to the shape of one that can: it returns the message and a nil error. |
| [`OCSPRequestDataType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#OCSPRequestDataType) | OCSPRequestDataType returns a valid OCSPRequestDataType with its required fields. |
| [`OverstayRuleListType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#OverstayRuleListType) | OverstayRuleListType returns a valid OverstayRuleListType with its required fields. |
| [`OverstayRuleType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#OverstayRuleType) | OverstayRuleType returns a valid OverstayRuleType with its required fields. |
| [`PeriodicEventStreamParamsType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#PeriodicEventStreamParamsType) | PeriodicEventStreamParamsType returns a valid PeriodicEventStreamParamsType with its required fields. |
| [`PriceLevelScheduleEntryType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#PriceLevelScheduleEntryType) | PriceLevelScheduleEntryType returns a valid PriceLevelScheduleEntryType with its required fields. |
| [`PriceLevelScheduleType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#PriceLevelScheduleType) | PriceLevelScheduleType returns a valid PriceLevelScheduleType with its required fields. |
| [`PriceRuleStackType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#PriceRuleStackType) | PriceRuleStackType returns a valid PriceRuleStackType with its required fields. |
| [`PriceRuleType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#PriceRuleType) | PriceRuleType returns a valid PriceRuleType with its required fields. |
| [`PriceType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#PriceType) | PriceType returns a valid PriceType with its required fields. |
| [`RationalNumberType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#RationalNumberType) | RationalNumberType returns a valid RationalNumberType with its required fields. |
| [`ReactivePowerParamsType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#ReactivePowerParamsType) | ReactivePowerParamsType returns a valid ReactivePowerParamsType with its required fields. |
| [`RelativeTimeIntervalType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#RelativeTimeIntervalType) | RelativeTimeIntervalType returns a valid RelativeTimeIntervalType with its required fields. |
| [`ReportDataType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#ReportDataType) | ReportDataType returns a valid ReportDataType with its required fields. |
| [`RequireEqual`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#RequireEqual) | RequireEqual fails the test unless got and want are deeply equal. |
| [`RequireFieldError`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#RequireFieldError) | RequireFieldError fails the test unless err holds at least one \*types.ValidationError and the Field of each one is field or a path inside it, such as "field.status" or "field\[0\]". |
| [`RequireNoError`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#RequireNoError) | RequireNoError fails the test now if err is not nil. |
| [`SalesTariffEntryType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#SalesTariffEntryType) | SalesTariffEntryType returns a valid SalesTariffEntryType with its required fields. |
| [`SalesTariffType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#SalesTariffType) | SalesTariffType returns a valid SalesTariffType with its required fields. |
| [`SampledValueType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#SampledValueType) | SampledValueType returns a valid SampledValueType with its required fields. |
| [`SetMonitoringDataType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#SetMonitoringDataType) | SetMonitoringDataType returns a valid SetMonitoringDataType with its required fields. |
| [`SetMonitoringResultType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#SetMonitoringResultType) | SetMonitoringResultType returns a valid SetMonitoringResultType with its required fields. |
| [`SetVariableDataType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#SetVariableDataType) | SetVariableDataType returns a valid SetVariableDataType with its required fields. |
| [`SetVariableResultType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#SetVariableResultType) | SetVariableResultType returns a valid SetVariableResultType with its required fields. |
| [`SignedMeterValueType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#SignedMeterValueType) | SignedMeterValueType returns a valid SignedMeterValueType with its required fields. |
| [`StatusInfoType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#StatusInfoType) | StatusInfoType returns a valid StatusInfoType with its required fields. |
| [`StreamDataElementType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#StreamDataElementType) | StreamDataElementType returns a valid StreamDataElementType with its required fields. |
| [`String100`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#String100) | String100 returns a valid String100. |
| [`String1000`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#String1000) | String1000 returns a valid String1000. |
| [`String10000`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#String10000) | String10000 returns a valid String10000. |
| [`String1024`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#String1024) | String1024 returns a valid String1024. |
| [`String11000`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#String11000) | String11000 returns a valid String11000. |
| [`String128`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#String128) | String128 returns a valid String128. |
| [`String16`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#String16) | String16 returns a valid String16. |
| [`String160`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#String160) | String160 returns a valid String160. |
| [`String17000`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#String17000) | String17000 returns a valid String17000. |
| [`String18000`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#String18000) | String18000 returns a valid String18000. |
| [`String20`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#String20) | String20 returns a valid String20. |
| [`String200`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#String200) | String200 returns a valid String200. |
| [`String2000`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#String2000) | String2000 returns a valid String2000. |
| [`String25`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#String25) | String25 returns a valid String25. |
| [`String2500`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#String2500) | String2500 returns a valid String2500. |
| [`String255`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#String255) | String255 returns a valid String255. |
| [`String256`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#String256) | String256 returns a valid String256. |
| [`String3`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#String3) | String3 returns a valid String3. |
| [`String32`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#String32) | String32 returns a valid String32. |
| [`String32768`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#String32768) | String32768 returns a valid String32768. |
| [`String48`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#String48) | String48 returns a valid String48. |
| [`String50`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#String50) | String50 returns a valid String50. |
| [`String500`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#String500) | String500 returns a valid String500. |
| [`String512`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#String512) | String512 returns a valid String512. |
| [`String5500`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#String5500) | String5500 returns a valid String5500. |
| [`String60`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#String60) | String60 returns a valid String60. |
| [`String64`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#String64) | String64 returns a valid String64. |
| [`String8`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#String8) | String8 returns a valid String8. |
| [`String80`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#String80) | String80 returns a valid String80. |
| [`String800`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#String800) | String800 returns a valid String800. |
| [`String88`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#String88) | String88 returns a valid String88. |
| [`TariffAssignmentType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#TariffAssignmentType) | TariffAssignmentType returns a valid TariffAssignmentType with its required fields. |
| [`TariffConditionsFixedType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#TariffConditionsFixedType) | TariffConditionsFixedType returns a valid TariffConditionsFixedType with its required fields. |
| [`TariffConditionsType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#TariffConditionsType) | TariffConditionsType returns a valid TariffConditionsType with its required fields. |
| [`TariffEnergyPriceType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#TariffEnergyPriceType) | TariffEnergyPriceType returns a valid TariffEnergyPriceType with its required fields. |
| [`TariffEnergyType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#TariffEnergyType) | TariffEnergyType returns a valid TariffEnergyType with its required fields. |
| [`TariffFixedPriceType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#TariffFixedPriceType) | TariffFixedPriceType returns a valid TariffFixedPriceType with its required fields. |
| [`TariffFixedType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#TariffFixedType) | TariffFixedType returns a valid TariffFixedType with its required fields. |
| [`TariffTimePriceType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#TariffTimePriceType) | TariffTimePriceType returns a valid TariffTimePriceType with its required fields. |
| [`TariffTimeType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#TariffTimeType) | TariffTimeType returns a valid TariffTimeType with its required fields. |
| [`TariffType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#TariffType) | TariffType returns a valid TariffType with its required fields. |
| [`TaxRateType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#TaxRateType) | TaxRateType returns a valid TaxRateType with its required fields. |
| [`TaxRuleType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#TaxRuleType) | TaxRuleType returns a valid TaxRuleType with its required fields. |
| [`TotalCostType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#TotalCostType) | TotalCostType returns a valid TotalCostType with its required fields. |
| [`TotalPriceType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#TotalPriceType) | TotalPriceType returns a valid TotalPriceType with its required fields. |
| [`TotalUsageType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#TotalUsageType) | TotalUsageType returns a valid TotalUsageType with its required fields. |
| [`TransactionLimitType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#TransactionLimitType) | TransactionLimitType returns a valid TransactionLimitType with its required fields. |
| [`TransactionType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#TransactionType) | TransactionType returns a valid TransactionType with its required fields. |
| [`TxProfile`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#TxProfile) | TxProfile returns a valid ChargingProfileType whose ChargingProfilePurpose is TxProfile, as RequestStartTransactionRequest needs (section 1.66.1). |
| [`UnitOfMeasureType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#UnitOfMeasureType) | UnitOfMeasureType returns a valid UnitOfMeasureType with its required fields. |
| [`V2XChargingParametersType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#V2XChargingParametersType) | V2XChargingParametersType returns a valid V2XChargingParametersType with its required fields. |
| [`V2XFreqWattPointType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#V2XFreqWattPointType) | V2XFreqWattPointType returns a valid V2XFreqWattPointType with its required fields. |
| [`V2XSignalWattPointType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#V2XSignalWattPointType) | V2XSignalWattPointType returns a valid V2XSignalWattPointType with its required fields. |
| [`VPNType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#VPNType) | VPNType returns a valid VPNType with its required fields. |
| [`VariableAttributeType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#VariableAttributeType) | VariableAttributeType returns a valid VariableAttributeType with its required fields. |
| [`VariableCharacteristicsType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#VariableCharacteristicsType) | VariableCharacteristicsType returns a valid VariableCharacteristicsType with its required fields. |
| [`VariableMonitoringType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#VariableMonitoringType) | VariableMonitoringType returns a valid VariableMonitoringType with its required fields. |
| [`VariableType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#VariableType) | VariableType returns a valid VariableType with its required fields. |
| [`VoltageParamsType`](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil#VoltageParamsType) | VoltageParamsType returns a valid VoltageParamsType with its required fields. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21j/internal/testutil).
This package is part of [`ocpp21j`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
