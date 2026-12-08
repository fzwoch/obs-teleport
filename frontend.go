//
// obs-teleport. OBS Studio plugin.
// Copyright (C) 2021-2026 Florian Zwoch <fzwoch@gmail.com>
//
// This file is part of obs-teleport.
//
// obs-teleport is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 2 of the License, or
// (at your option) any later version.
//
// obs-teleport is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with obs-teleport. If not, see <http://www.gnu.org/licenses/>.
//

package main

//
// #include <obs-module.h>
// #include <obs-frontend-api.h>
// #include <util/platform.h>
//
// extern void frontend_cb(uintptr_t data);
// extern bool enabled_warning_callback(obs_properties_t *properties, obs_property_t *prop, obs_data_t *settings);
// extern bool quality_warning_callback(obs_properties_t *properties, obs_property_t *prop, obs_data_t *settings);
// extern bool advanced_callback(obs_properties_t *properties, obs_property_t *prop, obs_data_t *settings);
// extern void video_reset_cb(void *data, void *cd);
//
import "C"
import (
	"math"
	"runtime/cgo"
	"strconv"
	"unsafe"
)

var (
	teleport_enabled_str          = C.CString("teleport-enabled")
	teleport_enabled_readable_str = C.CString("Teleport Enabled")
	enabled_warning               = C.CString("enabled-warning")
	enabled_warning_str           = C.CString("Warning: While Teleport is enabled and a client is connected you will not be able to change OBS's output settings.")
	identifier_str                = C.CString("identifier")
	identifier_readable_str       = C.CString("Identifier")
	identifier_description_str    = C.CString("Name of the stream. Uses hostname if blank.")
	quality_str                   = C.CString("quality")
	quality_readable_str          = C.CString("Quality")
	quality_warning               = C.CString("quality-warning")
	quality_warning_str           = C.CString("Warning: A quality value over 90 is not recommended! Everything above 90 will most likely increase bandwidth by a lot, with very little visual quality gains. You can still try, but you have been warned.")
	audio_track_str               = C.CString("audio_track")
	audio_track_readable_str      = C.CString("Audio Track")
	audio_track_description_str   = C.CString("Selects the OBS audio track to transmit with the Teleport output.")
	audio_track_labels            = []*C.char{
		C.CString("Track 1"),
		C.CString("Track 2"),
		C.CString("Track 3"),
		C.CString("Track 4"),
		C.CString("Track 5"),
		C.CString("Track 6"),
	}
	advanced_str          = C.CString("advanced")
	advanced_readable_str = C.CString("Show Advanced")
	port_str              = C.CString("port")
	port_readable_str     = C.CString("TCP Port")
	port_description_str  = C.CString("0 means 'auto'. If you set this I really hope you know what you are doing and how to configure your firewall.")
	apply_str             = C.CString("Apply")
	empty_str             = C.CString("")
	config_str            = C.CString("obs-teleport.json")
	video_reset_str       = C.CString("video_reset")

	output *C.obs_output_t
	dummy  *C.obs_source_t
)

//export frontend_cb
func frontend_cb(data C.uintptr_t) {
	C.obs_frontend_open_source_properties(dummy)
}

//export frontend_event_cb
func frontend_event_cb(event C.enum_obs_frontend_event, data C.uintptr_t) {
	switch event {
	case C.OBS_FRONTEND_EVENT_FINISHED_LOADING:
		C.obs_frontend_add_tools_menu_item(frontend_str, C.obs_frontend_cb(unsafe.Pointer(C.frontend_cb)), nil)

		output = C.obs_output_create(output_str, frontend_str, nil, nil)
		dummy = C.obs_source_create(dummy_str, frontend_str, nil, nil)

		C.signal_handler_connect(C.obs_get_signal_handler(), video_reset_str, C.signal_callback_t(unsafe.Pointer(C.video_reset_cb)), nil)

		config := C.obs_module_get_config_path(C.obs_current_module(), nil)

		C.os_mkdirs(config)
		C.bfree(unsafe.Pointer(config))

		config = C.obs_module_get_config_path(C.obs_current_module(), config_str)

		settings := C.obs_data_create_from_json_file(config)
		C.obs_source_update(dummy, settings)
		C.obs_data_release(settings)

		C.bfree(unsafe.Pointer(config))
	case C.OBS_FRONTEND_EVENT_EXIT:
		C.signal_handler_disconnect(C.obs_get_signal_handler(), video_reset_str, C.signal_callback_t(unsafe.Pointer(C.video_reset_cb)), nil)

		if C.obs_output_active(output) {
			C.obs_output_stop(output)
		}

		config := C.obs_module_get_config_path(C.obs_current_module(), config_str)

		settings := C.obs_source_get_settings(dummy)
		C.obs_data_save_json(settings, config)
		C.obs_data_release(settings)

		C.bfree(unsafe.Pointer(config))

		C.obs_output_release(output)
		C.obs_source_release(dummy)
	}
}

//export video_reset_cb
func video_reset_cb(param unsafe.Pointer, cd unsafe.Pointer) {
	blog(C.LOG_INFO, "video reset")

	settings := C.obs_source_get_settings(dummy)
	C.obs_source_update(dummy, settings)
	C.obs_data_release(settings)
}

//export dummy_get_name
func dummy_get_name(type_data C.uintptr_t) *C.char {
	return nil
}

//export dummy_create
func dummy_create(settings *C.obs_data_t, source *C.obs_source_t) C.uintptr_t {
	h := &struct{}{}

	return C.uintptr_t(cgo.NewHandle(h))
}

//export dummy_destroy
func dummy_destroy(data C.uintptr_t) {
	cgo.Handle(data).Delete()
}

//export enabled_warning_callback
func enabled_warning_callback(properties *C.obs_properties_t, prop *C.obs_property_t, settings *C.obs_data_t) C.bool {
	enabled := bool(C.obs_data_get_bool(settings, teleport_enabled_str))
	warning := C.obs_properties_get(properties, enabled_warning)

	if enabled {
		C.obs_property_set_visible(warning, true)
	} else {
		C.obs_property_set_visible(warning, false)
	}

	return true
}

//export quality_warning_callback
func quality_warning_callback(properties *C.obs_properties_t, prop *C.obs_property_t, settings *C.obs_data_t) C.bool {
	quality := int(C.obs_data_get_int(settings, quality_str))
	warning := C.obs_properties_get(properties, quality_warning)
	visible := C.obs_property_visible(warning)

	if quality > 90 {
		C.obs_property_set_visible(warning, true)
	} else {
		C.obs_property_set_visible(warning, false)
	}

	return visible != (quality > 90)
}

//export advanced_callback
func advanced_callback(properties *C.obs_properties_t, prop *C.obs_property_t, settings *C.obs_data_t) C.bool {
	enabled := C.obs_data_get_bool(settings, advanced_str)

	port := C.obs_properties_get(properties, port_str)
	C.obs_property_set_visible(port, enabled)

	return true
}

//export dummy_get_properties
func dummy_get_properties(data C.uintptr_t) *C.obs_properties_t {
	properties := C.obs_properties_create()

	C.obs_properties_set_flags(properties, C.OBS_PROPERTIES_DEFER_UPDATE)

	prop := C.obs_properties_add_bool(properties, teleport_enabled_str, teleport_enabled_readable_str)
	C.obs_property_set_modified_callback(prop, C.obs_property_modified_t(unsafe.Pointer(C.enabled_warning_callback)))

	prop = C.obs_properties_add_text(properties, identifier_str, identifier_readable_str, C.OBS_TEXT_DEFAULT)
	C.obs_property_set_long_description(prop, identifier_description_str)

	prop = C.obs_properties_add_int_slider(properties, quality_str, quality_readable_str, 1, 100, 1)
	C.obs_property_set_modified_callback(prop, C.obs_property_modified_t(unsafe.Pointer(C.quality_warning_callback)))

	prop = C.obs_properties_add_list(properties, audio_track_str, audio_track_readable_str, C.OBS_COMBO_TYPE_LIST, C.OBS_COMBO_FORMAT_INT)
	C.obs_property_set_long_description(prop, audio_track_description_str)
	for i, label := range audio_track_labels {
		C.obs_property_list_add_int(prop, label, C.longlong(i+1))
	}

	prop = C.obs_properties_add_text(properties, enabled_warning, enabled_warning_str, C.OBS_TEXT_INFO)
	C.obs_property_text_set_info_type(prop, C.OBS_TEXT_INFO_WARNING)

	prop = C.obs_properties_add_text(properties, quality_warning, quality_warning_str, C.OBS_TEXT_INFO)
	C.obs_property_text_set_info_type(prop, C.OBS_TEXT_INFO_WARNING)

	prop = C.obs_properties_add_bool(properties, advanced_str, advanced_readable_str)
	C.obs_property_set_modified_callback(prop, C.obs_property_modified_t(unsafe.Pointer(C.advanced_callback)))

	prop = C.obs_properties_add_int(properties, port_str, port_readable_str, 0, math.MaxUint16, 1)
	C.obs_property_set_long_description(prop, port_description_str)

	return properties
}

//export dummy_get_defaults
func dummy_get_defaults(settings *C.obs_data_t) {
	C.obs_data_set_default_bool(settings, teleport_enabled_str, false)
	C.obs_data_set_default_string(settings, identifier_str, empty_str)
	C.obs_data_set_default_int(settings, quality_str, 90)
	C.obs_data_set_default_int(settings, audio_track_str, defaultAudioTrack)
	C.obs_data_set_default_bool(settings, advanced_str, false)
	C.obs_data_set_default_int(settings, port_str, 0)
}

const (
	defaultAudioTrack = 1
	minAudioTrack     = 1
	maxAudioTrack     = 6
)

func normalizeAudioTrack(track int64) (int64, uint, bool) {
	if track < minAudioTrack || track > maxAudioTrack {
		return defaultAudioTrack, 0, false
	}
	return track, uint(track - 1), true
}

//export dummy_update
func dummy_update(data C.uintptr_t, settings *C.obs_data_t) {
	if !C.obs_output_can_begin_data_capture(output, 0) {
		C.obs_output_stop(output)
	}

	C.obs_output_release(output)
	output = C.obs_output_create(output_str, frontend_str, nil, nil)

	track, mixerIdx, valid := normalizeAudioTrack(int64(C.obs_data_get_int(settings, audio_track_str)))
	if !valid {
		blog(C.LOG_WARNING, "invalid audio track, falling back to Track 1")
	}
	C.obs_output_set_mixer(output, C.size_t(mixerIdx))
	blog(C.LOG_INFO, "audio track: "+strconv.FormatInt(track, 10)+" (mixer index: "+strconv.FormatUint(uint64(mixerIdx), 10)+")")

	if C.obs_data_get_bool(settings, teleport_enabled_str) {
		C.obs_output_start(output)
	}
}
