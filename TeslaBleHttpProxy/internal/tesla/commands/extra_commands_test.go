package commands

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"testing"

	"github.com/wimaha/TeslaBleHttpProxy/internal/api/models"
	"github.com/wimaha/TeslaBleHttpProxy/internal/ble/fakecar"
)

func TestExtraCommandsSendAndValidate(t *testing.T) {
	priv, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pubHex := hex.EncodeToString(priv.PublicKey().Bytes())

	cases := []struct {
		name   string
		cmd    string
		body   map[string]interface{}
		method string
	}{
		{"window vent", "window_control", map[string]interface{}{"command": "vent"}, "VentWindows"},
		{"window close", "window_control", map[string]interface{}{"command": "close"}, "CloseWindows"},
		{"seat heater", "remote_seat_heater_request", map[string]interface{}{"seat_position": "front_left", "level": float64(3)}, "SetSeatHeater"},
		{"seat cooler", "remote_seat_cooler_request", map[string]interface{}{"seat_position": "front_right", "seat_cooler_level": "med"}, "SetSeatCooler"},
		{"steering heater", "remote_steering_wheel_heater_request", map[string]interface{}{"on": true}, "SetSteeringWheelHeater"},
		{"auto seat", "remote_auto_seat_climate_request", map[string]interface{}{"auto_seat_position": "all", "auto_climate_on": true}, "AutoSeatAndClimate"},
		{"climate keeper dog", "set_climate_keeper_mode", map[string]interface{}{"climate_keeper_mode": "dog"}, "SetClimateKeeperMode"},
		{"bioweapon", "set_bioweapon_mode", map[string]interface{}{"on": true}, "SetBioweaponDefenseMode"},
		{"precond max", "set_preconditioning_max", map[string]interface{}{"on": true}, "SetPreconditioningMax"},
		{"cop", "set_cabin_overheat_protection", map[string]interface{}{"on": true, "fan_only": true}, "SetCabinOverheatProtection"},
		{"cop temp", "set_cop_temp", map[string]interface{}{"cop_temp": "medium"}, "SetCabinOverheatProtectionTemperature"},
		{"keep accessory", "set_keep_accessory_power_mode", map[string]interface{}{"on": true}, "SetKeepAccessoryPowerMode"},
		{"low power", "set_low_power_mode", map[string]interface{}{"on": false}, "SetLowPowerMode"},
		{"remote drive", "remote_start_drive", nil, "RemoteDrive"},
		{"pin on", "set_pin_to_drive", map[string]interface{}{"on": true, "password": "1234"}, "SetPINToDrive"},
		{"pin off", "set_pin_to_drive", map[string]interface{}{"on": false}, "SetPINToDrive"},
		{"pin clear", "clear_pin_to_drive_admin", nil, "ClearPINToDrive"},
		{"valet on", "set_valet_mode", map[string]interface{}{"on": true, "password": "1234"}, "SetValetMode"},
		{"valet reset", "reset_valet_pin", nil, "ResetValetPin"},
		{"guest on", "set_guest_mode", map[string]interface{}{"enable": true}, "SetGuestMode"},
		{"erase guest", "erase_user_data", nil, "EraseGuestData"},
		{"parental on", "parental_controls_on", map[string]interface{}{"pin": "1234"}, "ParentalControlsActivate"},
		{"parental off", "parental_controls_off", map[string]interface{}{"pin": "1234"}, "ParentalControlsDeactivate"},
		{"parental clear", "parental_controls_clear_pin", nil, "ParentalControlsClearPIN"},
		{"parental setting", "parental_controls_enable_setting", map[string]interface{}{"setting": "speed_limit", "enable": true}, "ParentalControlsEnableSetting"},
		{"parental limit", "parental_controls_set_speed_limit", map[string]interface{}{"limit_mph": float64(75)}, "ParentalControlsSetSpeedLimit"},
		{"media toggle", "media_toggle_playback", nil, "ToggleMediaPlayback"},
		{"volume set", "adjust_volume", map[string]interface{}{"volume": float64(5.5)}, "SetVolume"},
		{"volume up", "media_volume_up", nil, "VolumeUp"},
		{"volume down", "media_volume_down", nil, "VolumeDown"},
		{"next track", "media_next_track", nil, "MediaNextTrack"},
		{"prev track", "media_prev_track", nil, "MediaPreviousTrack"},
		{"next fav", "media_next_fav", nil, "MediaNextFavorite"},
		{"prev fav", "media_prev_fav", nil, "MediaPreviousFavorite"},
		{"sw update", "schedule_software_update", map[string]interface{}{"offset_sec": float64(60)}, "ScheduleSoftwareUpdate"},
		{"sw cancel", "cancel_software_update", nil, "CancelSoftwareUpdate"},
		{"open trunk", "open_trunk", nil, "OpenTrunk"},
		{"close trunk", "close_trunk", nil, "CloseTrunk"},
		{"ping", "ping", nil, "Ping"},
		{"list keys", "list_keys", nil, "KeySummary"},
		{"remove key", "remove_key", map[string]interface{}{"public_key_hex": pubHex}, "RemoveKey"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := ValidateBody(tc.cmd, tc.body); err != nil {
				t.Fatalf("ValidateBody(%q) failed: %v", tc.cmd, err)
			}
			car := fakecar.New(testVin)
			resp := &models.ApiResponse{}
			c := &Command{Command: tc.cmd, Body: tc.body, Response: resp}
			if _, err := c.Send(context.Background(), car); err != nil {
				t.Fatalf("Send(%q) failed: %v", tc.cmd, err)
			}
			if car.Count(tc.method) != 1 {
				t.Fatalf("expected %s called once, got calls=%v", tc.method, car.Methods())
			}
			if tc.cmd == "list_keys" {
				var keys []enrolledKeyInfo
				if err := json.Unmarshal(resp.Response, &keys); err != nil || len(keys) != 1 {
					t.Fatalf("unexpected list_keys response: %s (err=%v)", string(resp.Response), err)
				}
			}
		})
	}
}

func TestExtraCommandsValidationErrors(t *testing.T) {
	bad := []struct {
		cmd  string
		body map[string]interface{}
	}{
		{"window_control", map[string]interface{}{"command": "open"}},
		{"remote_seat_heater_request", map[string]interface{}{"seat_position": "front_left", "level": float64(5)}},
		{"remote_seat_cooler_request", map[string]interface{}{"seat_position": "rear_left", "seat_cooler_level": float64(1)}},
		{"adjust_volume", map[string]interface{}{"volume": float64(15)}},
		{"set_pin_to_drive", map[string]interface{}{"on": true, "password": "12"}},
		{"parental_controls_set_speed_limit", map[string]interface{}{"limit_mph": float64(120)}},
		{"remove_key", map[string]interface{}{"public_key_hex": "deadbeef"}},
	}
	for _, tc := range bad {
		if err := ValidateBody(tc.cmd, tc.body); err == nil {
			t.Errorf("expected ValidateBody(%q, %v) to fail", tc.cmd, tc.body)
		}
	}
}
