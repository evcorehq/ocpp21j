//go:build !functional && !integration

package ocpp21j_test

import (
	"testing"

	"github.com/evcorehq/ocpp21j"
)

// allActions returns the 91 actions of OCPP 2.1, in the order of Part 2,
// section 1.
//
//nolint:funlen,revive // One line for each action of the spec.
func allActions() []ocpp21j.Action {
	return []ocpp21j.Action{
		ocpp21j.ActionAdjustPeriodicEventStream,
		ocpp21j.ActionAFRRSignal,
		ocpp21j.ActionAuthorize,
		ocpp21j.ActionBatterySwap,
		ocpp21j.ActionBootNotification,
		ocpp21j.ActionCancelReservation,
		ocpp21j.ActionCertificateSigned,
		ocpp21j.ActionChangeAvailability,
		ocpp21j.ActionChangeTransactionTariff,
		ocpp21j.ActionClearCache,
		ocpp21j.ActionClearChargingProfile,
		ocpp21j.ActionClearDERControl,
		ocpp21j.ActionClearDisplayMessage,
		ocpp21j.ActionClearedChargingLimit,
		ocpp21j.ActionClearTariffs,
		ocpp21j.ActionClearVariableMonitoring,
		ocpp21j.ActionClosePeriodicEventStream,
		ocpp21j.ActionCostUpdated,
		ocpp21j.ActionCustomerInformation,
		ocpp21j.ActionDataTransfer,
		ocpp21j.ActionDeleteCertificate,
		ocpp21j.ActionFirmwareStatusNotification,
		ocpp21j.ActionGet15118EVCertificate,
		ocpp21j.ActionGetBaseReport,
		ocpp21j.ActionGetCertificateChainStatus,
		ocpp21j.ActionGetCertificateStatus,
		ocpp21j.ActionGetChargingProfiles,
		ocpp21j.ActionGetCompositeSchedule,
		ocpp21j.ActionGetDERControl,
		ocpp21j.ActionGetDisplayMessages,
		ocpp21j.ActionGetInstalledCertificateIds,
		ocpp21j.ActionGetLocalListVersion,
		ocpp21j.ActionGetLog,
		ocpp21j.ActionGetMonitoringReport,
		ocpp21j.ActionGetPeriodicEventStream,
		ocpp21j.ActionGetReport,
		ocpp21j.ActionGetTariffs,
		ocpp21j.ActionGetTransactionStatus,
		ocpp21j.ActionGetVariables,
		ocpp21j.ActionHeartbeat,
		ocpp21j.ActionInstallCertificate,
		ocpp21j.ActionLogStatusNotification,
		ocpp21j.ActionMeterValues,
		ocpp21j.ActionNotifyAllowedEnergyTransfer,
		ocpp21j.ActionNotifyChargingLimit,
		ocpp21j.ActionNotifyCustomerInformation,
		ocpp21j.ActionNotifyDERAlarm,
		ocpp21j.ActionNotifyDERStartStop,
		ocpp21j.ActionNotifyDisplayMessages,
		ocpp21j.ActionNotifyEVChargingNeeds,
		ocpp21j.ActionNotifyEVChargingSchedule,
		ocpp21j.ActionNotifyEvent,
		ocpp21j.ActionNotifyMonitoringReport,
		ocpp21j.ActionNotifyPeriodicEventStream,
		ocpp21j.ActionNotifyPriorityCharging,
		ocpp21j.ActionNotifyReport,
		ocpp21j.ActionNotifySettlement,
		ocpp21j.ActionNotifyWebPaymentStarted,
		ocpp21j.ActionOpenPeriodicEventStream,
		ocpp21j.ActionPublishFirmware,
		ocpp21j.ActionPublishFirmwareStatusNotification,
		ocpp21j.ActionPullDynamicScheduleUpdate,
		ocpp21j.ActionReportChargingProfiles,
		ocpp21j.ActionReportDERControl,
		ocpp21j.ActionRequestBatterySwap,
		ocpp21j.ActionRequestStartTransaction,
		ocpp21j.ActionRequestStopTransaction,
		ocpp21j.ActionReservationStatusUpdate,
		ocpp21j.ActionReserveNow,
		ocpp21j.ActionReset,
		ocpp21j.ActionSecurityEventNotification,
		ocpp21j.ActionSendLocalList,
		ocpp21j.ActionSetChargingProfile,
		ocpp21j.ActionSetDefaultTariff,
		ocpp21j.ActionSetDERControl,
		ocpp21j.ActionSetDisplayMessage,
		ocpp21j.ActionSetMonitoringBase,
		ocpp21j.ActionSetMonitoringLevel,
		ocpp21j.ActionSetNetworkProfile,
		ocpp21j.ActionSetVariableMonitoring,
		ocpp21j.ActionSetVariables,
		ocpp21j.ActionSignCertificate,
		ocpp21j.ActionStatusNotification,
		ocpp21j.ActionTransactionEvent,
		ocpp21j.ActionTriggerMessage,
		ocpp21j.ActionUnlockConnector,
		ocpp21j.ActionUnpublishFirmware,
		ocpp21j.ActionUpdateDynamicSchedule,
		ocpp21j.ActionUpdateFirmware,
		ocpp21j.ActionUsePriorityCharging,
		ocpp21j.ActionVatNumberValidation,
	}
}

// actionCount is the number of messages in OCPP 2.1 Part 2, section 1.
const actionCount = 91

func TestAction_count(t *testing.T) {
	t.Parallel()

	if len(allActions()) != actionCount {
		t.Fatalf(errFmtGotWant, len(allActions()), actionCount)
	}
}

func TestAction_IsValid_allActions(t *testing.T) {
	t.Parallel()

	for _, action := range allActions() {
		if !action.IsValid() {
			t.Errorf("%q: IsValid() = false", action)
		}
	}
}

func TestAction_IsValid_caseSensitive(t *testing.T) {
	t.Parallel()

	if ocpp21j.Action("heartbeat").IsValid() {
		t.Fatal(`"heartbeat" must not be valid: actions are case-sensitive`)
	}
}

func TestAction_IsValid_withRequestSuffix(t *testing.T) {
	t.Parallel()

	if ocpp21j.Action("HeartbeatRequest").IsValid() {
		t.Fatal(`"HeartbeatRequest" must not be valid: no "Request" suffix`)
	}
}

func TestAction_IsValid_empty(t *testing.T) {
	t.Parallel()

	if ocpp21j.Action("").IsValid() {
		t.Fatal(`"" must not be valid`)
	}
}

func TestAction_String(t *testing.T) {
	t.Parallel()

	if got := ocpp21j.ActionHeartbeat.String(); got != "Heartbeat" {
		t.Fatalf(errFmtGotWantQ, got, "Heartbeat")
	}
}
