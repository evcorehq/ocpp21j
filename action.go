package ocpp21j

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = Action("")

// Rules of OCPP-J 2.1 for the Action element, in the exact spec text.
const (
	// actionRule is the Action row of Table 5.
	actionRule = "The name of the remote procedure or action. This field " +
		"SHALL contain a case-sensitive string. The field SHALL contain the " +
		"OCPP Message name without the \"Request\" suffix."
	// sendActionRule is the Action row of Table 8.
	sendActionRule = "The name of the remote procedure or action. This " +
		"field SHALL contain a case-sensitive string. The field SHALL " +
		"contain the OCPP Message name."
)

// Action is the Action of a [Call] or a [Send]: "The name of the remote
// procedure or action. This field SHALL contain a case-sensitive string."
// For a CALL, "The field SHALL contain the OCPP Message name without the
// "Request" suffix" (Table 5); for a SEND, "The field SHALL contain the OCPP
// Message name" (Table 8).
//
// OCPP 2.1 has 91 actions, one for each message of OCPP 2.1 Edition 2,
// Part 2, section 1. The constants below hold them. IsValid reports whether
// a value is one of them.
//
// [Parse] keeps the Action as received, also when it is not one of the 91:
// section 4.1.7 makes an unknown Action a reason for a [CallError], and
// Table 9 gives it the code [ErrorCodeNotImplemented] ("Requested Action is
// not known by receiver"). The application decides whether to send it. Use
// IsValid to find out.
//
// A signed message of section 7 has the Action with "-Signed" appended,
// such as "BootNotification-Signed". IsValid reports false for it, and
// IsSigned reports true: pass the message to [ExtractSigned].
//
// Spec: OCPP-J 2.1, sections 4.1.6 and 4.2, Tables 5 and 8.
type Action string

// [Action] values: the messages of OCPP 2.1 Edition 2, Part 2, section 1.
const (
	// ActionAdjustPeriodicEventStream is "AdjustPeriodicEventStream", the
	// action of the messages AdjustPeriodicEventStreamRequest and
	// AdjustPeriodicEventStreamResponse (OCPP 2.1 Edition 2, Part 2, section
	// 1.1).
	ActionAdjustPeriodicEventStream Action = "AdjustPeriodicEventStream"
	// ActionAFRRSignal is "AFRRSignal", the action of the messages
	// AFRRSignalRequest and AFRRSignalResponse (OCPP 2.1 Edition 2, Part 2,
	// section 1.2).
	ActionAFRRSignal Action = "AFRRSignal"
	// ActionAuthorize is "Authorize", the action of the messages
	// AuthorizeRequest and AuthorizeResponse (OCPP 2.1 Edition 2, Part 2,
	// section 1.3).
	ActionAuthorize Action = "Authorize"
	// ActionBatterySwap is "BatterySwap", the action of the messages
	// BatterySwapRequest and BatterySwapResponse (OCPP 2.1 Edition 2, Part
	// 2, section 1.4).
	ActionBatterySwap Action = "BatterySwap"
	// ActionBootNotification is "BootNotification", the action of the
	// messages BootNotificationRequest and BootNotificationResponse (OCPP
	// 2.1 Edition 2, Part 2, section 1.5).
	ActionBootNotification Action = "BootNotification"
	// ActionCancelReservation is "CancelReservation", the action of the
	// messages CancelReservationRequest and CancelReservationResponse (OCPP
	// 2.1 Edition 2, Part 2, section 1.6).
	ActionCancelReservation Action = "CancelReservation"
	// ActionCertificateSigned is "CertificateSigned", the action of the
	// messages CertificateSignedRequest and CertificateSignedResponse (OCPP
	// 2.1 Edition 2, Part 2, section 1.7).
	ActionCertificateSigned Action = "CertificateSigned"
	// ActionChangeAvailability is "ChangeAvailability", the action of the
	// messages ChangeAvailabilityRequest and ChangeAvailabilityResponse
	// (OCPP 2.1 Edition 2, Part 2, section 1.8).
	ActionChangeAvailability Action = "ChangeAvailability"
	// ActionChangeTransactionTariff is "ChangeTransactionTariff", the action
	// of the messages ChangeTransactionTariffRequest and
	// ChangeTransactionTariffResponse (OCPP 2.1 Edition 2, Part 2, section
	// 1.9).
	ActionChangeTransactionTariff Action = "ChangeTransactionTariff"
	// ActionClearCache is "ClearCache", the action of the messages
	// ClearCacheRequest and ClearCacheResponse (OCPP 2.1 Edition 2, Part 2,
	// section 1.10).
	ActionClearCache Action = "ClearCache"
	// ActionClearChargingProfile is "ClearChargingProfile", the action of
	// the messages ClearChargingProfileRequest and
	// ClearChargingProfileResponse (OCPP 2.1 Edition 2, Part 2, section
	// 1.11).
	ActionClearChargingProfile Action = "ClearChargingProfile"
	// ActionClearDERControl is "ClearDERControl", the action of the messages
	// ClearDERControlRequest and ClearDERControlResponse (OCPP 2.1 Edition
	// 2, Part 2, section 1.12).
	ActionClearDERControl Action = "ClearDERControl"
	// ActionClearDisplayMessage is "ClearDisplayMessage", the action of the
	// messages ClearDisplayMessageRequest and ClearDisplayMessageResponse
	// (OCPP 2.1 Edition 2, Part 2, section 1.13).
	ActionClearDisplayMessage Action = "ClearDisplayMessage"
	// ActionClearedChargingLimit is "ClearedChargingLimit", the action of
	// the messages ClearedChargingLimitRequest and
	// ClearedChargingLimitResponse (OCPP 2.1 Edition 2, Part 2, section
	// 1.14).
	ActionClearedChargingLimit Action = "ClearedChargingLimit"
	// ActionClearTariffs is "ClearTariffs", the action of the messages
	// ClearTariffsRequest and ClearTariffsResponse (OCPP 2.1 Edition 2, Part
	// 2, section 1.15).
	ActionClearTariffs Action = "ClearTariffs"
	// ActionClearVariableMonitoring is "ClearVariableMonitoring", the action
	// of the messages ClearVariableMonitoringRequest and
	// ClearVariableMonitoringResponse (OCPP 2.1 Edition 2, Part 2, section
	// 1.16).
	ActionClearVariableMonitoring Action = "ClearVariableMonitoring"
	// ActionClosePeriodicEventStream is "ClosePeriodicEventStream", the
	// action of the messages ClosePeriodicEventStreamRequest and
	// ClosePeriodicEventStreamResponse (OCPP 2.1 Edition 2, Part 2, section
	// 1.17).
	ActionClosePeriodicEventStream Action = "ClosePeriodicEventStream"
	// ActionCostUpdated is "CostUpdated", the action of the messages
	// CostUpdatedRequest and CostUpdatedResponse (OCPP 2.1 Edition 2, Part
	// 2, section 1.18).
	ActionCostUpdated Action = "CostUpdated"
	// ActionCustomerInformation is "CustomerInformation", the action of the
	// messages CustomerInformationRequest and CustomerInformationResponse
	// (OCPP 2.1 Edition 2, Part 2, section 1.19).
	ActionCustomerInformation Action = "CustomerInformation"
	// ActionDataTransfer is "DataTransfer", the action of the messages
	// DataTransferRequest and DataTransferResponse (OCPP 2.1 Edition 2, Part
	// 2, section 1.20).
	ActionDataTransfer Action = "DataTransfer"
	// ActionDeleteCertificate is "DeleteCertificate", the action of the
	// messages DeleteCertificateRequest and DeleteCertificateResponse (OCPP
	// 2.1 Edition 2, Part 2, section 1.21).
	ActionDeleteCertificate Action = "DeleteCertificate"
	// ActionFirmwareStatusNotification is "FirmwareStatusNotification", the
	// action of the messages FirmwareStatusNotificationRequest and
	// FirmwareStatusNotificationResponse (OCPP 2.1 Edition 2, Part 2,
	// section 1.22).
	ActionFirmwareStatusNotification Action = "FirmwareStatusNotification"
	// ActionGet15118EVCertificate is "Get15118EVCertificate", the action of
	// the messages Get15118EVCertificateRequest and
	// Get15118EVCertificateResponse (OCPP 2.1 Edition 2, Part 2, section
	// 1.23).
	ActionGet15118EVCertificate Action = "Get15118EVCertificate"
	// ActionGetBaseReport is "GetBaseReport", the action of the messages
	// GetBaseReportRequest and GetBaseReportResponse (OCPP 2.1 Edition 2,
	// Part 2, section 1.24).
	ActionGetBaseReport Action = "GetBaseReport"
	// ActionGetCertificateChainStatus is "GetCertificateChainStatus", the
	// action of the messages GetCertificateChainStatusRequest and
	// GetCertificateChainStatusResponse (OCPP 2.1 Edition 2, Part 2, section
	// 1.25).
	ActionGetCertificateChainStatus Action = "GetCertificateChainStatus"
	// ActionGetCertificateStatus is "GetCertificateStatus", the action of
	// the messages GetCertificateStatusRequest and
	// GetCertificateStatusResponse (OCPP 2.1 Edition 2, Part 2, section
	// 1.26).
	ActionGetCertificateStatus Action = "GetCertificateStatus"
	// ActionGetChargingProfiles is "GetChargingProfiles", the action of the
	// messages GetChargingProfilesRequest and GetChargingProfilesResponse
	// (OCPP 2.1 Edition 2, Part 2, section 1.27).
	ActionGetChargingProfiles Action = "GetChargingProfiles"
	// ActionGetCompositeSchedule is "GetCompositeSchedule", the action of
	// the messages GetCompositeScheduleRequest and
	// GetCompositeScheduleResponse (OCPP 2.1 Edition 2, Part 2, section
	// 1.28).
	ActionGetCompositeSchedule Action = "GetCompositeSchedule"
	// ActionGetDERControl is "GetDERControl", the action of the messages
	// GetDERControlRequest and GetDERControlResponse (OCPP 2.1 Edition 2,
	// Part 2, section 1.29).
	ActionGetDERControl Action = "GetDERControl"
	// ActionGetDisplayMessages is "GetDisplayMessages", the action of the
	// messages GetDisplayMessagesRequest and GetDisplayMessagesResponse
	// (OCPP 2.1 Edition 2, Part 2, section 1.30).
	ActionGetDisplayMessages Action = "GetDisplayMessages"
	// ActionGetInstalledCertificateIds is "GetInstalledCertificateIds", the
	// action of the messages GetInstalledCertificateIdsRequest and
	// GetInstalledCertificateIdsResponse (OCPP 2.1 Edition 2, Part 2,
	// section 1.31).
	//nolint:revive // The spec name, GetInstalledCertificateIdsRequest.
	ActionGetInstalledCertificateIds Action = "GetInstalledCertificateIds"
	// ActionGetLocalListVersion is "GetLocalListVersion", the action of the
	// messages GetLocalListVersionRequest and GetLocalListVersionResponse
	// (OCPP 2.1 Edition 2, Part 2, section 1.32).
	ActionGetLocalListVersion Action = "GetLocalListVersion"
	// ActionGetLog is "GetLog", the action of the messages GetLogRequest and
	// GetLogResponse (OCPP 2.1 Edition 2, Part 2, section 1.33).
	ActionGetLog Action = "GetLog"
	// ActionGetMonitoringReport is "GetMonitoringReport", the action of the
	// messages GetMonitoringReportRequest and GetMonitoringReportResponse
	// (OCPP 2.1 Edition 2, Part 2, section 1.34).
	ActionGetMonitoringReport Action = "GetMonitoringReport"
	// ActionGetPeriodicEventStream is "GetPeriodicEventStream", the action
	// of the messages GetPeriodicEventStreamRequest and
	// GetPeriodicEventStreamResponse (OCPP 2.1 Edition 2, Part 2, section
	// 1.35).
	ActionGetPeriodicEventStream Action = "GetPeriodicEventStream"
	// ActionGetReport is "GetReport", the action of the messages
	// GetReportRequest and GetReportResponse (OCPP 2.1 Edition 2, Part 2,
	// section 1.36).
	ActionGetReport Action = "GetReport"
	// ActionGetTariffs is "GetTariffs", the action of the messages
	// GetTariffsRequest and GetTariffsResponse (OCPP 2.1 Edition 2, Part 2,
	// section 1.37).
	ActionGetTariffs Action = "GetTariffs"
	// ActionGetTransactionStatus is "GetTransactionStatus", the action of
	// the messages GetTransactionStatusRequest and
	// GetTransactionStatusResponse (OCPP 2.1 Edition 2, Part 2, section
	// 1.38).
	ActionGetTransactionStatus Action = "GetTransactionStatus"
	// ActionGetVariables is "GetVariables", the action of the messages
	// GetVariablesRequest and GetVariablesResponse (OCPP 2.1 Edition 2, Part
	// 2, section 1.39).
	ActionGetVariables Action = "GetVariables"
	// ActionHeartbeat is "Heartbeat", the action of the messages
	// HeartbeatRequest and HeartbeatResponse (OCPP 2.1 Edition 2, Part 2,
	// section 1.40).
	ActionHeartbeat Action = "Heartbeat"
	// ActionInstallCertificate is "InstallCertificate", the action of the
	// messages InstallCertificateRequest and InstallCertificateResponse
	// (OCPP 2.1 Edition 2, Part 2, section 1.41).
	ActionInstallCertificate Action = "InstallCertificate"
	// ActionLogStatusNotification is "LogStatusNotification", the action of
	// the messages LogStatusNotificationRequest and
	// LogStatusNotificationResponse (OCPP 2.1 Edition 2, Part 2, section
	// 1.42).
	ActionLogStatusNotification Action = "LogStatusNotification"
	// ActionMeterValues is "MeterValues", the action of the messages
	// MeterValuesRequest and MeterValuesResponse (OCPP 2.1 Edition 2, Part
	// 2, section 1.43).
	ActionMeterValues Action = "MeterValues"
	// ActionNotifyAllowedEnergyTransfer is "NotifyAllowedEnergyTransfer",
	// the action of the messages NotifyAllowedEnergyTransferRequest and
	// NotifyAllowedEnergyTransferResponse (OCPP 2.1 Edition 2, Part 2,
	// section 1.44).
	ActionNotifyAllowedEnergyTransfer Action = "NotifyAllowedEnergyTransfer"
	// ActionNotifyChargingLimit is "NotifyChargingLimit", the action of the
	// messages NotifyChargingLimitRequest and NotifyChargingLimitResponse
	// (OCPP 2.1 Edition 2, Part 2, section 1.45).
	ActionNotifyChargingLimit Action = "NotifyChargingLimit"
	// ActionNotifyCustomerInformation is "NotifyCustomerInformation", the
	// action of the messages NotifyCustomerInformationRequest and
	// NotifyCustomerInformationResponse (OCPP 2.1 Edition 2, Part 2, section
	// 1.46).
	ActionNotifyCustomerInformation Action = "NotifyCustomerInformation"
	// ActionNotifyDERAlarm is "NotifyDERAlarm", the action of the messages
	// NotifyDERAlarmRequest and NotifyDERAlarmResponse (OCPP 2.1 Edition 2,
	// Part 2, section 1.47).
	ActionNotifyDERAlarm Action = "NotifyDERAlarm"
	// ActionNotifyDERStartStop is "NotifyDERStartStop", the action of the
	// messages NotifyDERStartStopRequest and NotifyDERStartStopResponse
	// (OCPP 2.1 Edition 2, Part 2, section 1.48).
	ActionNotifyDERStartStop Action = "NotifyDERStartStop"
	// ActionNotifyDisplayMessages is "NotifyDisplayMessages", the action of
	// the messages NotifyDisplayMessagesRequest and
	// NotifyDisplayMessagesResponse (OCPP 2.1 Edition 2, Part 2, section
	// 1.49).
	ActionNotifyDisplayMessages Action = "NotifyDisplayMessages"
	// ActionNotifyEVChargingNeeds is "NotifyEVChargingNeeds", the action of
	// the messages NotifyEVChargingNeedsRequest and
	// NotifyEVChargingNeedsResponse (OCPP 2.1 Edition 2, Part 2, section
	// 1.50).
	ActionNotifyEVChargingNeeds Action = "NotifyEVChargingNeeds"
	// ActionNotifyEVChargingSchedule is "NotifyEVChargingSchedule", the
	// action of the messages NotifyEVChargingScheduleRequest and
	// NotifyEVChargingScheduleResponse (OCPP 2.1 Edition 2, Part 2, section
	// 1.51).
	ActionNotifyEVChargingSchedule Action = "NotifyEVChargingSchedule"
	// ActionNotifyEvent is "NotifyEvent", the action of the messages
	// NotifyEventRequest and NotifyEventResponse (OCPP 2.1 Edition 2, Part
	// 2, section 1.52).
	ActionNotifyEvent Action = "NotifyEvent"
	// ActionNotifyMonitoringReport is "NotifyMonitoringReport", the action
	// of the messages NotifyMonitoringReportRequest and
	// NotifyMonitoringReportResponse (OCPP 2.1 Edition 2, Part 2, section
	// 1.53).
	ActionNotifyMonitoringReport Action = "NotifyMonitoringReport"
	// ActionNotifyPeriodicEventStream is "NotifyPeriodicEventStream", the
	// action of the SEND message NotifyPeriodicEventStream (OCPP 2.1 Edition
	// 2, Part 2, section 1.54). It is the only message of OCPP 2.1 without a
	// response.
	ActionNotifyPeriodicEventStream Action = "NotifyPeriodicEventStream"
	// ActionNotifyPriorityCharging is "NotifyPriorityCharging", the action
	// of the messages NotifyPriorityChargingRequest and
	// NotifyPriorityChargingResponse (OCPP 2.1 Edition 2, Part 2, section
	// 1.55).
	ActionNotifyPriorityCharging Action = "NotifyPriorityCharging"
	// ActionNotifyReport is "NotifyReport", the action of the messages
	// NotifyReportRequest and NotifyReportResponse (OCPP 2.1 Edition 2, Part
	// 2, section 1.56).
	ActionNotifyReport Action = "NotifyReport"
	// ActionNotifySettlement is "NotifySettlement", the action of the
	// messages NotifySettlementRequest and NotifySettlementResponse (OCPP
	// 2.1 Edition 2, Part 2, section 1.57).
	ActionNotifySettlement Action = "NotifySettlement"
	// ActionNotifyWebPaymentStarted is "NotifyWebPaymentStarted", the action
	// of the messages NotifyWebPaymentStartedRequest and
	// NotifyWebPaymentStartedResponse (OCPP 2.1 Edition 2, Part 2, section
	// 1.58).
	ActionNotifyWebPaymentStarted Action = "NotifyWebPaymentStarted"
	// ActionOpenPeriodicEventStream is "OpenPeriodicEventStream", the action
	// of the messages OpenPeriodicEventStreamRequest and
	// OpenPeriodicEventStreamResponse (OCPP 2.1 Edition 2, Part 2, section
	// 1.59).
	ActionOpenPeriodicEventStream Action = "OpenPeriodicEventStream"
	// ActionPublishFirmware is "PublishFirmware", the action of the messages
	// PublishFirmwareRequest and PublishFirmwareResponse (OCPP 2.1 Edition
	// 2, Part 2, section 1.60).
	ActionPublishFirmware Action = "PublishFirmware"
	// ActionPublishFirmwareStatusNotification is
	// "PublishFirmwareStatusNotification", the action of the messages
	// PublishFirmwareStatusNotificationRequest and
	// PublishFirmwareStatusNotificationResponse (OCPP 2.1 Edition 2, Part 2,
	// section 1.61).
	ActionPublishFirmwareStatusNotification Action = "PublishFirmwareStatusNotification"
	// ActionPullDynamicScheduleUpdate is "PullDynamicScheduleUpdate", the
	// action of the messages PullDynamicScheduleUpdateRequest and
	// PullDynamicScheduleUpdateResponse (OCPP 2.1 Edition 2, Part 2, section
	// 1.62).
	ActionPullDynamicScheduleUpdate Action = "PullDynamicScheduleUpdate"
	// ActionReportChargingProfiles is "ReportChargingProfiles", the action
	// of the messages ReportChargingProfilesRequest and
	// ReportChargingProfilesResponse (OCPP 2.1 Edition 2, Part 2, section
	// 1.63).
	ActionReportChargingProfiles Action = "ReportChargingProfiles"
	// ActionReportDERControl is "ReportDERControl", the action of the
	// messages ReportDERControlRequest and ReportDERControlResponse (OCPP
	// 2.1 Edition 2, Part 2, section 1.64).
	ActionReportDERControl Action = "ReportDERControl"
	// ActionRequestBatterySwap is "RequestBatterySwap", the action of the
	// messages RequestBatterySwapRequest and RequestBatterySwapResponse
	// (OCPP 2.1 Edition 2, Part 2, section 1.65).
	ActionRequestBatterySwap Action = "RequestBatterySwap"
	// ActionRequestStartTransaction is "RequestStartTransaction", the action
	// of the messages RequestStartTransactionRequest and
	// RequestStartTransactionResponse (OCPP 2.1 Edition 2, Part 2, section
	// 1.66).
	ActionRequestStartTransaction Action = "RequestStartTransaction"
	// ActionRequestStopTransaction is "RequestStopTransaction", the action
	// of the messages RequestStopTransactionRequest and
	// RequestStopTransactionResponse (OCPP 2.1 Edition 2, Part 2, section
	// 1.67).
	ActionRequestStopTransaction Action = "RequestStopTransaction"
	// ActionReservationStatusUpdate is "ReservationStatusUpdate", the action
	// of the messages ReservationStatusUpdateRequest and
	// ReservationStatusUpdateResponse (OCPP 2.1 Edition 2, Part 2, section
	// 1.68).
	ActionReservationStatusUpdate Action = "ReservationStatusUpdate"
	// ActionReserveNow is "ReserveNow", the action of the messages
	// ReserveNowRequest and ReserveNowResponse (OCPP 2.1 Edition 2, Part 2,
	// section 1.69).
	ActionReserveNow Action = "ReserveNow"
	// ActionReset is "Reset", the action of the messages ResetRequest and
	// ResetResponse (OCPP 2.1 Edition 2, Part 2, section 1.70).
	ActionReset Action = "Reset"
	// ActionSecurityEventNotification is "SecurityEventNotification", the
	// action of the messages SecurityEventNotificationRequest and
	// SecurityEventNotificationResponse (OCPP 2.1 Edition 2, Part 2, section
	// 1.71).
	ActionSecurityEventNotification Action = "SecurityEventNotification"
	// ActionSendLocalList is "SendLocalList", the action of the messages
	// SendLocalListRequest and SendLocalListResponse (OCPP 2.1 Edition 2,
	// Part 2, section 1.72).
	ActionSendLocalList Action = "SendLocalList"
	// ActionSetChargingProfile is "SetChargingProfile", the action of the
	// messages SetChargingProfileRequest and SetChargingProfileResponse
	// (OCPP 2.1 Edition 2, Part 2, section 1.73).
	ActionSetChargingProfile Action = "SetChargingProfile"
	// ActionSetDefaultTariff is "SetDefaultTariff", the action of the
	// messages SetDefaultTariffRequest and SetDefaultTariffResponse (OCPP
	// 2.1 Edition 2, Part 2, section 1.74).
	ActionSetDefaultTariff Action = "SetDefaultTariff"
	// ActionSetDERControl is "SetDERControl", the action of the messages
	// SetDERControlRequest and SetDERControlResponse (OCPP 2.1 Edition 2,
	// Part 2, section 1.75).
	ActionSetDERControl Action = "SetDERControl"
	// ActionSetDisplayMessage is "SetDisplayMessage", the action of the
	// messages SetDisplayMessageRequest and SetDisplayMessageResponse (OCPP
	// 2.1 Edition 2, Part 2, section 1.76).
	ActionSetDisplayMessage Action = "SetDisplayMessage"
	// ActionSetMonitoringBase is "SetMonitoringBase", the action of the
	// messages SetMonitoringBaseRequest and SetMonitoringBaseResponse (OCPP
	// 2.1 Edition 2, Part 2, section 1.77).
	ActionSetMonitoringBase Action = "SetMonitoringBase"
	// ActionSetMonitoringLevel is "SetMonitoringLevel", the action of the
	// messages SetMonitoringLevelRequest and SetMonitoringLevelResponse
	// (OCPP 2.1 Edition 2, Part 2, section 1.78).
	ActionSetMonitoringLevel Action = "SetMonitoringLevel"
	// ActionSetNetworkProfile is "SetNetworkProfile", the action of the
	// messages SetNetworkProfileRequest and SetNetworkProfileResponse (OCPP
	// 2.1 Edition 2, Part 2, section 1.79).
	ActionSetNetworkProfile Action = "SetNetworkProfile"
	// ActionSetVariableMonitoring is "SetVariableMonitoring", the action of
	// the messages SetVariableMonitoringRequest and
	// SetVariableMonitoringResponse (OCPP 2.1 Edition 2, Part 2, section
	// 1.80).
	ActionSetVariableMonitoring Action = "SetVariableMonitoring"
	// ActionSetVariables is "SetVariables", the action of the messages
	// SetVariablesRequest and SetVariablesResponse (OCPP 2.1 Edition 2, Part
	// 2, section 1.81).
	ActionSetVariables Action = "SetVariables"
	// ActionSignCertificate is "SignCertificate", the action of the messages
	// SignCertificateRequest and SignCertificateResponse (OCPP 2.1 Edition
	// 2, Part 2, section 1.82).
	ActionSignCertificate Action = "SignCertificate"
	// ActionStatusNotification is "StatusNotification", the action of the
	// messages StatusNotificationRequest and StatusNotificationResponse
	// (OCPP 2.1 Edition 2, Part 2, section 1.83).
	ActionStatusNotification Action = "StatusNotification"
	// ActionTransactionEvent is "TransactionEvent", the action of the
	// messages TransactionEventRequest and TransactionEventResponse (OCPP
	// 2.1 Edition 2, Part 2, section 1.84).
	ActionTransactionEvent Action = "TransactionEvent"
	// ActionTriggerMessage is "TriggerMessage", the action of the messages
	// TriggerMessageRequest and TriggerMessageResponse (OCPP 2.1 Edition 2,
	// Part 2, section 1.85).
	ActionTriggerMessage Action = "TriggerMessage"
	// ActionUnlockConnector is "UnlockConnector", the action of the messages
	// UnlockConnectorRequest and UnlockConnectorResponse (OCPP 2.1 Edition
	// 2, Part 2, section 1.86).
	ActionUnlockConnector Action = "UnlockConnector"
	// ActionUnpublishFirmware is "UnpublishFirmware", the action of the
	// messages UnpublishFirmwareRequest and UnpublishFirmwareResponse (OCPP
	// 2.1 Edition 2, Part 2, section 1.87).
	ActionUnpublishFirmware Action = "UnpublishFirmware"
	// ActionUpdateDynamicSchedule is "UpdateDynamicSchedule", the action of
	// the messages UpdateDynamicScheduleRequest and
	// UpdateDynamicScheduleResponse (OCPP 2.1 Edition 2, Part 2, section
	// 1.88).
	ActionUpdateDynamicSchedule Action = "UpdateDynamicSchedule"
	// ActionUpdateFirmware is "UpdateFirmware", the action of the messages
	// UpdateFirmwareRequest and UpdateFirmwareResponse (OCPP 2.1 Edition 2,
	// Part 2, section 1.89).
	ActionUpdateFirmware Action = "UpdateFirmware"
	// ActionUsePriorityCharging is "UsePriorityCharging", the action of the
	// messages UsePriorityChargingRequest and UsePriorityChargingResponse
	// (OCPP 2.1 Edition 2, Part 2, section 1.90).
	ActionUsePriorityCharging Action = "UsePriorityCharging"
	// ActionVatNumberValidation is "VatNumberValidation", the action of the
	// messages VatNumberValidationRequest and VatNumberValidationResponse
	// (OCPP 2.1 Edition 2, Part 2, section 1.91).
	ActionVatNumberValidation Action = "VatNumberValidation"
)

// IsValid reports whether the value is one of the 91 [Action] values of
// OCPP 2.1. The match is case-sensitive (OCPP-J 2.1, Tables 5 and 8).
//
//nolint:funlen,revive // One case for each action of the spec.
func (a Action) IsValid() bool {
	switch a {
	case ActionAdjustPeriodicEventStream,
		ActionAFRRSignal,
		ActionAuthorize,
		ActionBatterySwap,
		ActionBootNotification,
		ActionCancelReservation,
		ActionCertificateSigned,
		ActionChangeAvailability,
		ActionChangeTransactionTariff,
		ActionClearCache,
		ActionClearChargingProfile,
		ActionClearDERControl,
		ActionClearDisplayMessage,
		ActionClearedChargingLimit,
		ActionClearTariffs,
		ActionClearVariableMonitoring,
		ActionClosePeriodicEventStream,
		ActionCostUpdated,
		ActionCustomerInformation,
		ActionDataTransfer,
		ActionDeleteCertificate,
		ActionFirmwareStatusNotification,
		ActionGet15118EVCertificate,
		ActionGetBaseReport,
		ActionGetCertificateChainStatus,
		ActionGetCertificateStatus,
		ActionGetChargingProfiles,
		ActionGetCompositeSchedule,
		ActionGetDERControl,
		ActionGetDisplayMessages,
		ActionGetInstalledCertificateIds,
		ActionGetLocalListVersion,
		ActionGetLog,
		ActionGetMonitoringReport,
		ActionGetPeriodicEventStream,
		ActionGetReport,
		ActionGetTariffs,
		ActionGetTransactionStatus,
		ActionGetVariables,
		ActionHeartbeat,
		ActionInstallCertificate,
		ActionLogStatusNotification,
		ActionMeterValues,
		ActionNotifyAllowedEnergyTransfer,
		ActionNotifyChargingLimit,
		ActionNotifyCustomerInformation,
		ActionNotifyDERAlarm,
		ActionNotifyDERStartStop,
		ActionNotifyDisplayMessages,
		ActionNotifyEVChargingNeeds,
		ActionNotifyEVChargingSchedule,
		ActionNotifyEvent,
		ActionNotifyMonitoringReport,
		ActionNotifyPeriodicEventStream,
		ActionNotifyPriorityCharging,
		ActionNotifyReport,
		ActionNotifySettlement,
		ActionNotifyWebPaymentStarted,
		ActionOpenPeriodicEventStream,
		ActionPublishFirmware,
		ActionPublishFirmwareStatusNotification,
		ActionPullDynamicScheduleUpdate,
		ActionReportChargingProfiles,
		ActionReportDERControl,
		ActionRequestBatterySwap,
		ActionRequestStartTransaction,
		ActionRequestStopTransaction,
		ActionReservationStatusUpdate,
		ActionReserveNow,
		ActionReset,
		ActionSecurityEventNotification,
		ActionSendLocalList,
		ActionSetChargingProfile,
		ActionSetDefaultTariff,
		ActionSetDERControl,
		ActionSetDisplayMessage,
		ActionSetMonitoringBase,
		ActionSetMonitoringLevel,
		ActionSetNetworkProfile,
		ActionSetVariableMonitoring,
		ActionSetVariables,
		ActionSignCertificate,
		ActionStatusNotification,
		ActionTransactionEvent,
		ActionTriggerMessage,
		ActionUnlockConnector,
		ActionUnpublishFirmware,
		ActionUpdateDynamicSchedule,
		ActionUpdateFirmware,
		ActionUsePriorityCharging,
		ActionVatNumberValidation:
		return true
	default:
		return false
	}
}

// String returns the Action as written on the wire.
func (a Action) String() string {
	return string(a)
}
