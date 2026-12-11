package commands

import (
	"context"
	"crypto/ecdh"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/teslamotors/vehicle-command/pkg/protocol/protobuf/carserver"
	"github.com/teslamotors/vehicle-command/pkg/vehicle"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

type enrolledKeyInfo struct {
	Slot         uint32 `json:"slot"`
	Role         string `json:"role"`
	FormFactor   string `json:"form_factor"`
	PublicKeyHex string `json:"public_key_hex"`
}

func sendExtraCommand(ctx context.Context, car Vehicle, command *Command) (handled bool, shouldRetry bool, err error) {
	switch command.Command {
	case "window_control":
		action, err := parseWindowCommand(command.Body)
		if err != nil {
			return true, false, err
		}
		if action == "vent" {
			if err := car.VentWindows(ctx); err != nil {
				return true, true, fmt.Errorf("failed to vent windows: %s", err)
			}
		} else {
			if err := car.CloseWindows(ctx); err != nil {
				return true, true, fmt.Errorf("failed to close windows: %s", err)
			}
		}
		return true, false, nil

	case "remote_seat_heater_request":
		seat, level, err := parseSeatHeater(command.Body)
		if err != nil {
			return true, false, err
		}
		if err := car.SetSeatHeater(ctx, map[vehicle.SeatPosition]vehicle.Level{seat: level}); err != nil {
			return true, true, fmt.Errorf("failed to set seat heater: %s", err)
		}
		return true, false, nil

	case "remote_seat_cooler_request":
		seat, level, err := parseSeatCooler(command.Body)
		if err != nil {
			return true, false, err
		}
		if err := car.SetSeatCooler(ctx, level, seat); err != nil {
			return true, true, fmt.Errorf("failed to set seat cooler: %s", err)
		}
		return true, false, nil

	case "remote_steering_wheel_heater_request":
		on, err := parseBoolField(command.Body, "on")
		if err != nil {
			return true, false, err
		}
		if err := car.SetSteeringWheelHeater(ctx, on); err != nil {
			return true, true, fmt.Errorf("failed to set steering wheel heater: %s", err)
		}
		return true, false, nil

	case "remote_auto_seat_climate_request":
		seats, on, err := parseAutoSeatClimate(command.Body)
		if err != nil {
			return true, false, err
		}
		if err := car.AutoSeatAndClimate(ctx, seats, on); err != nil {
			return true, true, fmt.Errorf("failed to set auto seat climate: %s", err)
		}
		return true, false, nil

	case "set_climate_keeper_mode":
		mode, override, err := parseClimateKeeperMode(command.Body)
		if err != nil {
			return true, false, err
		}
		if err := car.SetClimateKeeperMode(ctx, mode, override); err != nil {
			return true, true, fmt.Errorf("failed to set climate keeper mode: %s", err)
		}
		return true, false, nil

	case "set_bioweapon_mode":
		on, override, err := parseBoolWithOptionalOverride(command.Body, "on", true)
		if err != nil {
			return true, false, err
		}
		if err := car.SetBioweaponDefenseMode(ctx, on, override); err != nil {
			return true, true, fmt.Errorf("failed to set bioweapon mode: %s", err)
		}
		return true, false, nil

	case "set_preconditioning_max":
		on, override, err := parseBoolWithOptionalOverride(command.Body, "on", false)
		if err != nil {
			return true, false, err
		}
		if err := car.SetPreconditioningMax(ctx, on, override); err != nil {
			return true, true, fmt.Errorf("failed to set preconditioning max: %s", err)
		}
		return true, false, nil

	case "set_cabin_overheat_protection":
		on, fanOnly, err := parseCabinOverheatProtection(command.Body)
		if err != nil {
			return true, false, err
		}
		if err := car.SetCabinOverheatProtection(ctx, on, fanOnly); err != nil {
			return true, true, fmt.Errorf("failed to set cabin overheat protection: %s", err)
		}
		return true, false, nil

	case "set_cop_temp":
		level, err := parseCopTemp(command.Body)
		if err != nil {
			return true, false, err
		}
		if err := car.SetCabinOverheatProtectionTemperature(ctx, level); err != nil {
			return true, true, fmt.Errorf("failed to set cabin overheat protection temp: %s", err)
		}
		return true, false, nil

	case "set_keep_accessory_power_mode":
		on, err := parseBoolField(command.Body, "on")
		if err != nil {
			return true, false, err
		}
		if err := car.SetKeepAccessoryPowerMode(ctx, on); err != nil {
			return true, true, fmt.Errorf("failed to set keep accessory power mode: %s", err)
		}
		return true, false, nil

	case "set_low_power_mode":
		on, err := parseBoolField(command.Body, "on")
		if err != nil {
			return true, false, err
		}
		if err := car.SetLowPowerMode(ctx, on); err != nil {
			return true, true, fmt.Errorf("failed to set low power mode: %s", err)
		}
		return true, false, nil

	case "remote_start_drive":
		if err := car.RemoteDrive(ctx); err != nil {
			return true, true, fmt.Errorf("failed to remote start drive: %s", err)
		}
		return true, false, nil

	case "set_pin_to_drive":
		on, pin, err := parseToggleWithPin(command.Body, "on", "password", "pin")
		if err != nil {
			return true, false, err
		}
		if err := car.SetPINToDrive(ctx, on, pin); err != nil {
			return true, true, fmt.Errorf("failed to set pin to drive: %s", err)
		}
		return true, false, nil

	case "clear_pin_to_drive_admin":
		if err := car.ClearPINToDrive(ctx); err != nil {
			return true, true, fmt.Errorf("failed to clear pin to drive: %s", err)
		}
		return true, false, nil

	case "set_valet_mode":
		on, pin, err := parseToggleWithPin(command.Body, "on", "password", "pin")
		if err != nil {
			return true, false, err
		}
		if err := car.SetValetMode(ctx, on, pin); err != nil {
			return true, true, fmt.Errorf("failed to set valet mode: %s", err)
		}
		return true, false, nil

	case "reset_valet_pin":
		if err := car.ResetValetPin(ctx); err != nil {
			return true, true, fmt.Errorf("failed to reset valet pin: %s", err)
		}
		return true, false, nil

	case "set_guest_mode":
		on, err := parseBoolFieldAny(command.Body, "enable", "on")
		if err != nil {
			return true, false, err
		}
		if err := car.SetGuestMode(ctx, on); err != nil {
			return true, true, fmt.Errorf("failed to set guest mode: %s", err)
		}
		return true, false, nil

	case "erase_user_data":
		if err := car.EraseGuestData(ctx); err != nil {
			return true, true, fmt.Errorf("failed to erase guest data: %s", err)
		}
		return true, false, nil

	case "parental_controls_on":
		pin, err := parsePinField(command.Body, "pin", "password")
		if err != nil {
			return true, false, err
		}
		if err := car.ParentalControlsActivate(ctx, pin); err != nil {
			return true, true, fmt.Errorf("failed to activate parental controls: %s", err)
		}
		return true, false, nil

	case "parental_controls_off":
		pin, err := parsePinField(command.Body, "pin", "password")
		if err != nil {
			return true, false, err
		}
		if err := car.ParentalControlsDeactivate(ctx, pin); err != nil {
			return true, true, fmt.Errorf("failed to deactivate parental controls: %s", err)
		}
		return true, false, nil

	case "parental_controls_clear_pin":
		if err := car.ParentalControlsClearPIN(ctx); err != nil {
			return true, true, fmt.Errorf("failed to clear parental controls pin: %s", err)
		}
		return true, false, nil

	case "parental_controls_enable_setting":
		setting, enable, err := parseParentalSetting(command.Body)
		if err != nil {
			return true, false, err
		}
		if err := car.ParentalControlsEnableSetting(ctx, setting, enable); err != nil {
			return true, true, fmt.Errorf("failed to set parental controls setting: %s", err)
		}
		return true, false, nil

	case "parental_controls_set_speed_limit":
		limit, err := parseSpeedLimitMPH(command.Body)
		if err != nil {
			return true, false, err
		}
		if err := car.ParentalControlsSetSpeedLimit(ctx, limit); err != nil {
			return true, true, fmt.Errorf("failed to set parental controls speed limit: %s", err)
		}
		return true, false, nil

	case "media_toggle_playback":
		if err := car.ToggleMediaPlayback(ctx); err != nil {
			return true, false, notRetried("failed to toggle media playback (not retried, it is a toggle): %s", err)
		}
		return true, false, nil

	case "adjust_volume":
		vol, err := parseVolume(command.Body)
		if err != nil {
			return true, false, err
		}
		if err := car.SetVolume(ctx, vol); err != nil {
			return true, true, fmt.Errorf("failed to adjust volume: %s", err)
		}
		return true, false, nil

	case "media_volume_up":
		if err := car.VolumeUp(ctx); err != nil {
			return true, true, fmt.Errorf("failed to turn volume up: %s", err)
		}
		return true, false, nil

	case "media_volume_down":
		if err := car.VolumeDown(ctx); err != nil {
			return true, true, fmt.Errorf("failed to turn volume down: %s", err)
		}
		return true, false, nil

	case "media_next_track":
		if err := car.MediaNextTrack(ctx); err != nil {
			return true, true, fmt.Errorf("failed to skip to next track: %s", err)
		}
		return true, false, nil

	case "media_prev_track":
		if err := car.MediaPreviousTrack(ctx); err != nil {
			return true, true, fmt.Errorf("failed to skip to previous track: %s", err)
		}
		return true, false, nil

	case "media_next_fav":
		if err := car.MediaNextFavorite(ctx); err != nil {
			return true, true, fmt.Errorf("failed to skip to next favorite: %s", err)
		}
		return true, false, nil

	case "media_prev_fav":
		if err := car.MediaPreviousFavorite(ctx); err != nil {
			return true, true, fmt.Errorf("failed to skip to previous favorite: %s", err)
		}
		return true, false, nil

	case "schedule_software_update":
		delay, err := parseSoftwareUpdateDelay(command.Body)
		if err != nil {
			return true, false, err
		}
		if err := car.ScheduleSoftwareUpdate(ctx, delay); err != nil {
			return true, true, fmt.Errorf("failed to schedule software update: %s", err)
		}
		return true, false, nil

	case "cancel_software_update":
		if err := car.CancelSoftwareUpdate(ctx); err != nil {
			return true, true, fmt.Errorf("failed to cancel software update: %s", err)
		}
		return true, false, nil

	case "open_trunk":
		if err := car.OpenTrunk(ctx); err != nil {
			return true, true, fmt.Errorf("failed to open trunk: %s", err)
		}
		return true, false, nil

	case "close_trunk":
		if err := car.CloseTrunk(ctx); err != nil {
			return true, true, fmt.Errorf("failed to close trunk: %s", err)
		}
		return true, false, nil

	case "ping":
		if err := car.Ping(ctx); err != nil {
			return true, true, fmt.Errorf("failed to ping vehicle: %s", err)
		}
		return true, false, nil

	case "list_keys":
		summary, err := car.KeySummary(ctx)
		if err != nil {
			return true, true, fmt.Errorf("failed to fetch key summary: %s", err)
		}
		keysOut := make([]enrolledKeyInfo, 0)
		var slot uint32
		for mask := summary.GetSlotMask(); mask > 0; mask >>= 1 {
			if mask&1 == 1 {
				details, err := car.KeyInfoBySlot(ctx, slot)
				if err != nil {
					if errors.Is(err, context.DeadlineExceeded) {
						return true, true, fmt.Errorf("failed fetching key slot %d: %s", slot, err)
					}
					slot++
					continue
				}
				if details != nil {
					keysOut = append(keysOut, enrolledKeyInfo{
						Slot:         slot,
						Role:         details.GetKeyRole().String(),
						FormFactor:   details.GetMetadataForKey().GetKeyFormFactor().String(),
						PublicKeyHex: fmt.Sprintf("%02x", details.GetPublicKey().GetPublicKeyRaw()),
					})
				}
			}
			slot++
		}
		b, err := json.Marshal(keysOut)
		if err != nil {
			return true, false, fmt.Errorf("failed to marshal key list: %s", err)
		}
		if command.Response != nil {
			command.Response.Response = b
		}
		return true, false, nil

	case "remove_key":
		pubKey, err := parsePublicKey(command.Body)
		if err != nil {
			return true, false, err
		}
		if err := car.RemoveKey(ctx, pubKey); err != nil {
			return true, true, fmt.Errorf("failed to remove key: %s", err)
		}
		return true, false, nil
	}
	return false, false, nil
}

func validateExtraBody(command string, body map[string]interface{}) (bool, error) {
	switch command {
	case "window_control":
		_, err := parseWindowCommand(body)
		return true, err
	case "remote_seat_heater_request":
		_, _, err := parseSeatHeater(body)
		return true, err
	case "remote_seat_cooler_request":
		_, _, err := parseSeatCooler(body)
		return true, err
	case "remote_steering_wheel_heater_request":
		_, err := parseBoolField(body, "on")
		return true, err
	case "remote_auto_seat_climate_request":
		_, _, err := parseAutoSeatClimate(body)
		return true, err
	case "set_climate_keeper_mode":
		_, _, err := parseClimateKeeperMode(body)
		return true, err
	case "set_bioweapon_mode":
		_, _, err := parseBoolWithOptionalOverride(body, "on", true)
		return true, err
	case "set_preconditioning_max":
		_, _, err := parseBoolWithOptionalOverride(body, "on", false)
		return true, err
	case "set_cabin_overheat_protection":
		_, _, err := parseCabinOverheatProtection(body)
		return true, err
	case "set_cop_temp":
		_, err := parseCopTemp(body)
		return true, err
	case "set_keep_accessory_power_mode":
		_, err := parseBoolField(body, "on")
		return true, err
	case "set_low_power_mode":
		_, err := parseBoolField(body, "on")
		return true, err
	case "set_pin_to_drive":
		_, _, err := parseToggleWithPin(body, "on", "password", "pin")
		return true, err
	case "set_valet_mode":
		_, _, err := parseToggleWithPin(body, "on", "password", "pin")
		return true, err
	case "set_guest_mode":
		_, err := parseBoolFieldAny(body, "enable", "on")
		return true, err
	case "parental_controls_on", "parental_controls_off":
		_, err := parsePinField(body, "pin", "password")
		return true, err
	case "parental_controls_enable_setting":
		_, _, err := parseParentalSetting(body)
		return true, err
	case "parental_controls_set_speed_limit":
		_, err := parseSpeedLimitMPH(body)
		return true, err
	case "adjust_volume":
		_, err := parseVolume(body)
		return true, err
	case "schedule_software_update":
		_, err := parseSoftwareUpdateDelay(body)
		return true, err
	case "remove_key":
		_, err := parsePublicKey(body)
		return true, err
	}
	return false, nil
}

func marshalExtraVehicleData(endpoint string, data *carserver.VehicleData) (json.RawMessage, error) {
	var msg proto.Message
	switch endpoint {
	case "closures_state":
		msg = data.GetClosuresState()
	case "tire_pressure_state":
		msg = data.GetTirePressureState()
	case "media_state":
		msg = data.GetMediaState()
	case "media_detail_state":
		msg = data.GetMediaDetailState()
	case "software_update_state":
		msg = data.GetSoftwareUpdateState()
	case "charge_schedule_state":
		msg = data.GetChargeScheduleState()
	case "preconditioning_schedule_state":
		msg = data.GetPreconditioningScheduleState()
	case "parental_controls_state":
		msg = data.GetParentalControlsState()
	default:
		return nil, fmt.Errorf("unsupported vehicle_data endpoint: %s", endpoint)
	}
	if msg == nil {
		return json.RawMessage("null"), nil
	}
	b, err := protojson.MarshalOptions{UseProtoNames: true}.Marshal(msg)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(b), nil
}

func parseWindowCommand(body map[string]interface{}) (string, error) {
	raw, ok := body["command"]
	if !ok || raw == nil {
		return "", invalidInput("command missing in body (must be \"vent\" or \"close\")")
	}
	s, ok := raw.(string)
	if !ok {
		return "", invalidInput("command has unsupported type %T", raw)
	}
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "vent":
		return "vent", nil
	case "close":
		return "close", nil
	default:
		return "", invalidInput("command must be \"vent\" or \"close\", got %q", s)
	}
}

func parseLevelValue(raw interface{}, fieldName string) (vehicle.Level, error) {
	if raw == nil {
		return vehicle.LevelOff, invalidInput("%s missing in body", fieldName)
	}
	switch v := raw.(type) {
	case float64:
		n := int(v)
		if float64(n) != v || n < 0 || n > 3 {
			return vehicle.LevelOff, invalidInput("%s must be 0..3, got %v", fieldName, v)
		}
		return vehicle.Level(n), nil
	case string:
		s := strings.ToLower(strings.TrimSpace(v))
		switch s {
		case "0", "off":
			return vehicle.LevelOff, nil
		case "1", "low":
			return vehicle.LevelLow, nil
		case "2", "med", "medium":
			return vehicle.LevelMed, nil
		case "3", "high":
			return vehicle.LevelHigh, nil
		default:
			return vehicle.LevelOff, invalidInput("%s must be 0..3 or off/low/med/high, got %q", fieldName, v)
		}
	default:
		return vehicle.LevelOff, invalidInput("%s has unsupported type %T", fieldName, raw)
	}
}

func parseSeatHeater(body map[string]interface{}) (vehicle.SeatPosition, vehicle.Level, error) {
	rawSeat, ok := body["seat_position"]
	if !ok || rawSeat == nil {
		rawSeat = body["heater"]
	}
	if rawSeat == nil {
		return vehicle.SeatUnknown, vehicle.LevelOff, invalidInput("seat_position (or heater) missing in body")
	}
	var seat vehicle.SeatPosition
	switch v := rawSeat.(type) {
	case float64:
		switch int(v) {
		case 0:
			seat = vehicle.SeatFrontLeft
		case 1:
			seat = vehicle.SeatFrontRight
		case 2:
			seat = vehicle.SeatSecondRowLeft
		case 3:
			seat = vehicle.SeatSecondRowLeftBack
		case 4:
			seat = vehicle.SeatSecondRowCenter
		case 5:
			seat = vehicle.SeatSecondRowRight
		case 6:
			seat = vehicle.SeatThirdRowLeft
		case 7:
			seat = vehicle.SeatThirdRowRight
		case 8:
			seat = vehicle.SeatSecondRowRightBack
		default:
			return vehicle.SeatUnknown, vehicle.LevelOff, invalidInput("invalid seat_position %v", v)
		}
	case string:
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "0", "front_left", "driver":
			seat = vehicle.SeatFrontLeft
		case "1", "front_right", "passenger":
			seat = vehicle.SeatFrontRight
		case "2", "rear_left", "second_row_left":
			seat = vehicle.SeatSecondRowLeft
		case "3", "rear_left_back", "second_row_left_back":
			seat = vehicle.SeatSecondRowLeftBack
		case "4", "rear_center", "second_row_center":
			seat = vehicle.SeatSecondRowCenter
		case "5", "rear_right", "second_row_right":
			seat = vehicle.SeatSecondRowRight
		case "6", "third_row_left":
			seat = vehicle.SeatThirdRowLeft
		case "7", "third_row_right":
			seat = vehicle.SeatThirdRowRight
		case "8", "rear_right_back", "second_row_right_back":
			seat = vehicle.SeatSecondRowRightBack
		default:
			return vehicle.SeatUnknown, vehicle.LevelOff, invalidInput("invalid seat_position %q", v)
		}
	default:
		return vehicle.SeatUnknown, vehicle.LevelOff, invalidInput("seat_position has unsupported type %T", rawSeat)
	}

	level, err := parseLevelValue(body["level"], "level")
	if err != nil {
		return vehicle.SeatUnknown, vehicle.LevelOff, err
	}
	return seat, level, nil
}

func parseSeatCooler(body map[string]interface{}) (vehicle.SeatPosition, vehicle.Level, error) {
	rawSeat := body["seat_position"]
	if rawSeat == nil {
		return vehicle.SeatUnknown, vehicle.LevelOff, invalidInput("seat_position missing in body")
	}
	var seat vehicle.SeatPosition
	switch v := rawSeat.(type) {
	case float64:
		switch int(v) {
		case 1:
			seat = vehicle.SeatFrontLeft
		case 2:
			seat = vehicle.SeatFrontRight
		default:
			return vehicle.SeatUnknown, vehicle.LevelOff, invalidInput("seat_position for cooler must be 1 (front_left) or 2 (front_right), got %v", v)
		}
	case string:
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "1", "front_left", "driver":
			seat = vehicle.SeatFrontLeft
		case "2", "front_right", "passenger":
			seat = vehicle.SeatFrontRight
		default:
			return vehicle.SeatUnknown, vehicle.LevelOff, invalidInput("seat_position for cooler must be front_left or front_right, got %q", v)
		}
	default:
		return vehicle.SeatUnknown, vehicle.LevelOff, invalidInput("seat_position has unsupported type %T", rawSeat)
	}

	rawLevel := body["seat_cooler_level"]
	if rawLevel == nil {
		rawLevel = body["level"]
	}
	level, err := parseLevelValue(rawLevel, "seat_cooler_level")
	if err != nil {
		return vehicle.SeatUnknown, vehicle.LevelOff, err
	}
	return seat, level, nil
}

func parseAutoSeatClimate(body map[string]interface{}) ([]vehicle.SeatPosition, bool, error) {
	rawSeat := body["auto_seat_position"]
	if rawSeat == nil {
		rawSeat = body["seat_position"]
	}
	if rawSeat == nil {
		return nil, false, invalidInput("auto_seat_position missing in body")
	}
	var seats []vehicle.SeatPosition
	switch v := rawSeat.(type) {
	case float64:
		switch int(v) {
		case 1:
			seats = []vehicle.SeatPosition{vehicle.SeatFrontLeft}
		case 2:
			seats = []vehicle.SeatPosition{vehicle.SeatFrontRight}
		default:
			return nil, false, invalidInput("auto_seat_position must be 1 (front_left) or 2 (front_right), got %v", v)
		}
	case string:
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "1", "front_left", "driver":
			seats = []vehicle.SeatPosition{vehicle.SeatFrontLeft}
		case "2", "front_right", "passenger":
			seats = []vehicle.SeatPosition{vehicle.SeatFrontRight}
		case "all", "both":
			seats = []vehicle.SeatPosition{vehicle.SeatFrontLeft, vehicle.SeatFrontRight}
		default:
			return nil, false, invalidInput("auto_seat_position must be front_left, front_right, or all, got %q", v)
		}
	default:
		return nil, false, invalidInput("auto_seat_position has unsupported type %T", rawSeat)
	}

	on, err := parseBoolFieldAny(body, "auto_climate_on", "on")
	if err != nil {
		return nil, false, err
	}
	return seats, on, nil
}

func parseClimateKeeperMode(body map[string]interface{}) (vehicle.ClimateKeeperMode, bool, error) {
	raw := body["climate_keeper_mode"]
	if raw == nil {
		return vehicle.ClimateKeeperModeOff, false, invalidInput("climate_keeper_mode missing in body")
	}
	var mode vehicle.ClimateKeeperMode
	switch v := raw.(type) {
	case float64:
		switch int(v) {
		case 0:
			mode = vehicle.ClimateKeeperModeOff
		case 1:
			mode = vehicle.ClimateKeeperModeOn
		case 2:
			mode = vehicle.ClimateKeeperModeDog
		case 3:
			mode = vehicle.ClimateKeeperModeCamp
		default:
			return vehicle.ClimateKeeperModeOff, false, invalidInput("climate_keeper_mode must be 0..3, got %v", v)
		}
	case string:
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "0", "off":
			mode = vehicle.ClimateKeeperModeOff
		case "1", "on", "keep":
			mode = vehicle.ClimateKeeperModeOn
		case "2", "dog":
			mode = vehicle.ClimateKeeperModeDog
		case "3", "camp":
			mode = vehicle.ClimateKeeperModeCamp
		default:
			return vehicle.ClimateKeeperModeOff, false, invalidInput("climate_keeper_mode must be off/keep/dog/camp (or 0..3), got %q", v)
		}
	default:
		return vehicle.ClimateKeeperModeOff, false, invalidInput("climate_keeper_mode has unsupported type %T", raw)
	}

	override := false
	if _, ok := body["manual_override"]; ok && body["manual_override"] != nil {
		var err error
		override, err = parseBoolField(body, "manual_override")
		if err != nil {
			return vehicle.ClimateKeeperModeOff, false, err
		}
	}
	return mode, override, nil
}

func parseBoolWithOptionalOverride(body map[string]interface{}, key string, defaultOverride bool) (bool, bool, error) {
	on, err := parseBoolField(body, key)
	if err != nil {
		return false, false, err
	}
	override := defaultOverride
	if _, ok := body["manual_override"]; ok && body["manual_override"] != nil {
		override, err = parseBoolField(body, "manual_override")
		if err != nil {
			return false, false, err
		}
	}
	return on, override, nil
}

func parseCabinOverheatProtection(body map[string]interface{}) (bool, bool, error) {
	on, err := parseBoolField(body, "on")
	if err != nil {
		return false, false, err
	}
	fanOnly := false
	if _, ok := body["fan_only"]; ok && body["fan_only"] != nil {
		fanOnly, err = parseBoolField(body, "fan_only")
		if err != nil {
			return false, false, err
		}
	}
	return on, fanOnly, nil
}

func parseCopTemp(body map[string]interface{}) (vehicle.Level, error) {
	raw := body["cop_temp"]
	if raw == nil {
		return vehicle.LevelOff, invalidInput("cop_temp missing in body")
	}
	switch v := raw.(type) {
	case float64:
		switch int(v) {
		case 0:
			return vehicle.LevelLow, nil
		case 1:
			return vehicle.LevelMed, nil
		case 2:
			return vehicle.LevelHigh, nil
		default:
			return vehicle.LevelOff, invalidInput("cop_temp must be 0 (low), 1 (medium), or 2 (high), got %v", v)
		}
	case string:
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "0", "low":
			return vehicle.LevelLow, nil
		case "1", "med", "medium":
			return vehicle.LevelMed, nil
		case "2", "high":
			return vehicle.LevelHigh, nil
		default:
			return vehicle.LevelOff, invalidInput("cop_temp must be low/medium/high (or 0..2), got %q", v)
		}
	default:
		return vehicle.LevelOff, invalidInput("cop_temp has unsupported type %T", raw)
	}
}

func parseBoolFieldAny(body map[string]interface{}, keys ...string) (bool, error) {
	for _, k := range keys {
		if _, ok := body[k]; ok && body[k] != nil {
			return parseBoolField(body, k)
		}
	}
	return false, invalidInput("%s missing in body", keys[0])
}

func parsePinField(body map[string]interface{}, keys ...string) (string, error) {
	for _, k := range keys {
		if raw, ok := body[k]; ok && raw != nil {
			var pin string
			switch v := raw.(type) {
			case string:
				pin = strings.TrimSpace(v)
			case float64:
				pin = fmt.Sprintf("%04d", int(v))
			default:
				return "", invalidInput("%s has unsupported type %T", k, raw)
			}
			if !vehicle.IsValidPIN(pin) {
				return "", invalidInput("%s must be a 4-digit PIN", k)
			}
			return pin, nil
		}
	}
	return "", invalidInput("%s missing in body", keys[0])
}

func parseToggleWithPin(body map[string]interface{}, toggleKey string, pinKeys ...string) (bool, string, error) {
	on, err := parseBoolField(body, toggleKey)
	if err != nil {
		return false, "", err
	}
	hasPin := false
	for _, k := range pinKeys {
		if raw, ok := body[k]; ok && raw != nil {
			if s, isStr := raw.(string); !isStr || strings.TrimSpace(s) != "" {
				hasPin = true
				break
			}
		}
	}
	if !on && !hasPin {
		return false, "", nil
	}
	pin, err := parsePinField(body, pinKeys...)
	if err != nil {
		return false, "", err
	}
	return on, pin, nil
}

func parseParentalSetting(body map[string]interface{}) (vehicle.ParentalControlsSetting, bool, error) {
	raw := body["setting"]
	if raw == nil {
		return 0, false, invalidInput("setting missing in body")
	}
	s, ok := raw.(string)
	if !ok {
		return 0, false, invalidInput("setting has unsupported type %T", raw)
	}
	var setting vehicle.ParentalControlsSetting
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "speed_limit":
		setting = vehicle.ParentalControlsSettingSpeedLimit
	case "acceleration":
		setting = vehicle.ParentalControlsSettingAcceleration
	case "safety_features":
		setting = vehicle.ParentalControlsSettingSafetyFeatures
	case "curfew":
		setting = vehicle.ParentalControlsSettingCurfew
	case "browser_blocked":
		setting = vehicle.ParentalControlsSettingBrowserBlocked
	case "theater_blocked":
		setting = vehicle.ParentalControlsSettingTheaterBlocked
	case "arcade_blocked":
		setting = vehicle.ParentalControlsSettingArcadeBlocked
	default:
		return 0, false, invalidInput("unknown parental controls setting %q", s)
	}
	enable, err := parseBoolFieldAny(body, "enable", "on")
	if err != nil {
		return 0, false, err
	}
	return setting, enable, nil
}

func parseSpeedLimitMPH(body map[string]interface{}) (float64, error) {
	v, found, err := parseFloatField(body, "limit_mph")
	if err != nil {
		return 0, err
	}
	if !found {
		return 0, invalidInput("limit_mph missing in body")
	}
	if v < 50 || v > 90 {
		return 0, invalidInput("limit_mph %.1f out of range 50-90 mph", v)
	}
	return float64(v), nil
}

func parseVolume(body map[string]interface{}) (float32, error) {
	v, found, err := parseFloatField(body, "volume")
	if err != nil {
		return 0, err
	}
	if !found {
		return 0, invalidInput("volume missing in body")
	}
	if v < 0 || v > 10 {
		return 0, invalidInput("volume %.1f out of range 0-10", v)
	}
	return v, nil
}

func parseSoftwareUpdateDelay(body map[string]interface{}) (time.Duration, error) {
	if body == nil || body["offset_sec"] == nil {
		return 0, nil
	}
	sec, err := parseInt32Field(body, "offset_sec")
	if err != nil {
		return 0, err
	}
	if sec < 0 {
		return 0, invalidInput("offset_sec must be >= 0, got %d", sec)
	}
	return time.Duration(sec) * time.Second, nil
}

func parsePublicKey(body map[string]interface{}) (*ecdh.PublicKey, error) {
	if body == nil {
		return nil, invalidInput("public_key_pem or public_key_hex missing in body")
	}
	if rawPem, ok := body["public_key_pem"].(string); ok && strings.TrimSpace(rawPem) != "" {
		block, _ := pem.Decode([]byte(rawPem))
		if block == nil {
			return nil, invalidInput("public_key_pem is not valid PEM")
		}
		pubAny, err := x509.ParsePKIXPublicKey(block.Bytes)
		if err != nil {
			return nil, invalidInput("failed to parse public_key_pem: %s", err)
		}
		ecPub, ok := pubAny.(*ecdh.PublicKey)
		if ok {
			return ecPub, nil
		}
		type ecdhConverter interface {
			ECDH() (*ecdh.PublicKey, error)
		}
		if conv, ok := pubAny.(ecdhConverter); ok {
			return conv.ECDH()
		}
		return nil, invalidInput("public_key_pem is not an ECDSA/ECDH P-256 public key")
	}
	if rawHex, ok := body["public_key_hex"].(string); ok && strings.TrimSpace(rawHex) != "" {
		cleaned := strings.TrimPrefix(strings.TrimSpace(rawHex), "0x")
		rawBytes, err := hex.DecodeString(cleaned)
		if err != nil {
			return nil, invalidInput("public_key_hex decode error: %s", err)
		}
		pub, err := ecdh.P256().NewPublicKey(rawBytes)
		if err != nil {
			return nil, invalidInput("public_key_hex is not a valid P-256 public key: %s", err)
		}
		return pub, nil
	}
	// Allow integer string edge case to give clear message
	if _, hasPem := body["public_key_pem"]; hasPem {
		return nil, invalidInput("public_key_pem must be a non-empty string")
	}
	if _, hasHex := body["public_key_hex"]; hasHex {
		return nil, invalidInput("public_key_hex must be a non-empty string")
	}
	return nil, invalidInput("public_key_pem or public_key_hex missing in body")
}

// Keep strconv referenced if needed; helper for any numeric parsing.
var _ = strconv.Atoi
