package commands

import (
	"context"
	"crypto/ecdh"
	"fmt"
	"strings"
	"time"

	"github.com/teslamotors/vehicle-command/pkg/protocol/protobuf/carserver"
	"github.com/teslamotors/vehicle-command/pkg/protocol/protobuf/keys"
	"github.com/teslamotors/vehicle-command/pkg/protocol/protobuf/signatures"
	universal "github.com/teslamotors/vehicle-command/pkg/protocol/protobuf/universalmessage"
	"github.com/teslamotors/vehicle-command/pkg/protocol/protobuf/vcsec"
	"github.com/teslamotors/vehicle-command/pkg/vehicle"
	"github.com/wimaha/TeslaBleHttpProxy/internal/api/models"
)

type DomainType string

var Domain = struct {
	None         DomainType
	VCSEC        DomainType
	Infotainment DomainType
}{
	None:         "",
	VCSEC:        "vcsec",
	Infotainment: "infotainment",
}

// Vehicle is the part of *vehicle.Vehicle that Send uses. Tests pass a simulated car instead.
type Vehicle interface {
	VIN() string
	Wakeup(ctx context.Context) error
	ClimateOn(ctx context.Context) error
	ClimateOff(ctx context.Context) error
	ChangeClimateTemp(ctx context.Context, driverCelsius float32, passengerCelsius float32) error
	ChargePortOpen(ctx context.Context) error
	ChargePortClose(ctx context.Context) error
	FlashLights(ctx context.Context) error
	HonkHorn(ctx context.Context) error
	Lock(ctx context.Context) error
	Unlock(ctx context.Context) error
	OpenFrunk(ctx context.Context) error
	ActuateTrunk(ctx context.Context) error
	SetSentryMode(ctx context.Context, state bool) error
	ChargeStart(ctx context.Context) error
	ChargeStop(ctx context.Context) error
	SetChargingAmps(ctx context.Context, amps int32) error
	ChangeChargeLimit(ctx context.Context, chargeLimitPercent int32) error
	AddChargeSchedule(ctx context.Context, schedule *vehicle.ChargeSchedule) error
	RemoveChargeSchedule(ctx context.Context, id uint64) error
	SessionInfo(ctx context.Context, publicKey *ecdh.PublicKey, domain universal.Domain) (*signatures.SessionInfo, error)
	SendAddKeyRequestWithRole(ctx context.Context, publicKey *ecdh.PublicKey, role keys.Role, formFactor vcsec.KeyFormFactor) error
	GetState(ctx context.Context, category vehicle.StateCategory) (*carserver.VehicleData, error)
	BodyControllerState(ctx context.Context) (*vcsec.VehicleStatus, error)
	VentWindows(ctx context.Context) error
	CloseWindows(ctx context.Context) error
	SetSeatHeater(ctx context.Context, levels map[vehicle.SeatPosition]vehicle.Level) error
	SetSeatCooler(ctx context.Context, level vehicle.Level, seat vehicle.SeatPosition) error
	SetSteeringWheelHeater(ctx context.Context, enabled bool) error
	AutoSeatAndClimate(ctx context.Context, positions []vehicle.SeatPosition, enabled bool) error
	SetClimateKeeperMode(ctx context.Context, mode vehicle.ClimateKeeperMode, override bool) error
	SetBioweaponDefenseMode(ctx context.Context, enabled bool, manualOverride bool) error
	SetPreconditioningMax(ctx context.Context, enabled bool, manualOverride bool) error
	SetCabinOverheatProtection(ctx context.Context, enabled bool, fanOnly bool) error
	SetCabinOverheatProtectionTemperature(ctx context.Context, level vehicle.Level) error
	SetKeepAccessoryPowerMode(ctx context.Context, enable bool) error
	SetLowPowerMode(ctx context.Context, enable bool) error
	RemoteDrive(ctx context.Context) error
	SetPINToDrive(ctx context.Context, enabled bool, pin string) error
	ClearPINToDrive(ctx context.Context) error
	SetValetMode(ctx context.Context, on bool, valetPassword string) error
	ResetValetPin(ctx context.Context) error
	SetGuestMode(ctx context.Context, enabled bool) error
	EraseGuestData(ctx context.Context) error
	ParentalControlsActivate(ctx context.Context, pin string) error
	ParentalControlsDeactivate(ctx context.Context, pin string) error
	ParentalControlsClearPIN(ctx context.Context) error
	ParentalControlsEnableSetting(ctx context.Context, setting vehicle.ParentalControlsSetting, enable bool) error
	ParentalControlsSetSpeedLimit(ctx context.Context, limitMPH float64) error
	ToggleMediaPlayback(ctx context.Context) error
	SetVolume(ctx context.Context, volume float32) error
	VolumeUp(ctx context.Context) error
	VolumeDown(ctx context.Context) error
	MediaNextTrack(ctx context.Context) error
	MediaPreviousTrack(ctx context.Context) error
	MediaNextFavorite(ctx context.Context) error
	MediaPreviousFavorite(ctx context.Context) error
	ScheduleSoftwareUpdate(ctx context.Context, delay time.Duration) error
	CancelSoftwareUpdate(ctx context.Context) error
	OpenTrunk(ctx context.Context) error
	CloseTrunk(ctx context.Context) error
	Ping(ctx context.Context) error
	KeySummary(ctx context.Context) (*vcsec.WhitelistInfo, error)
	KeyInfoBySlot(ctx context.Context, slot uint32) (*vcsec.WhitelistEntryInfo, error)
	RemoveKey(ctx context.Context, publicKey *ecdh.PublicKey) error
}

var _ Vehicle = (*vehicle.Vehicle)(nil)

type Command struct {
	Command    string
	Domain     DomainType
	Vin        string
	Body       map[string]interface{}
	Response   *models.ApiResponse
	AutoWakeup bool
}

// 'charge_state', 'climate_state', 'closures_state', 'drive_state', 'gui_settings', 'location_data', 'charge_schedule_data', 'preconditioning_schedule_data', 'vehicle_config', 'vehicle_state', 'vehicle_data_combo'
var categoriesByName = map[string]vehicle.StateCategory{
	"charge_state":                   vehicle.StateCategoryCharge,
	"climate_state":                  vehicle.StateCategoryClimate,
	"drive":                          vehicle.StateCategoryDrive,
	"drive_state":                    vehicle.StateCategoryDrive,
	"closures_state":                 vehicle.StateCategoryClosures,
	"charge-schedule":                vehicle.StateCategoryChargeSchedule,
	"charge_schedule_state":          vehicle.StateCategoryChargeSchedule,
	"precondition-schedule":          vehicle.StateCategoryPreconditioningSchedule,
	"preconditioning_schedule_state": vehicle.StateCategoryPreconditioningSchedule,
	"tire-pressure":                  vehicle.StateCategoryTirePressure,
	"tire_pressure_state":            vehicle.StateCategoryTirePressure,
	"media":                          vehicle.StateCategoryMedia,
	"media_state":                    vehicle.StateCategoryMedia,
	"media-detail":                   vehicle.StateCategoryMediaDetail,
	"media_detail_state":             vehicle.StateCategoryMediaDetail,
	"software-update":                vehicle.StateCategorySoftwareUpdate,
	"software_update_state":          vehicle.StateCategorySoftwareUpdate,
	"parental-controls":              vehicle.StateCategoryParentalControls,
	"parental_controls_state":        vehicle.StateCategoryParentalControls,
}

func GetCategory(nameStr string) (vehicle.StateCategory, error) {
	if category, ok := categoriesByName[strings.ToLower(nameStr)]; ok {
		return category, nil
	}
	return 0, fmt.Errorf("unrecognized state category '%s'", nameStr)
}
