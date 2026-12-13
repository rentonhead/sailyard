package detect

import "strings"

// PermissionSpec ties a permission name used in sailyard.yaml to the native
// identifiers that ask for it. Only permissions that people are asked about
// are listed. Normal Android permissions such as INTERNET need no reason
// text, so they aren't tracked.
type PermissionSpec struct {
	Name    string
	IOSKeys []string // Info.plist usage description keys, any one of which counts
	Android []string // android.permission.* names
}

var permissionSpecs = []PermissionSpec{
	{"camera", []string{"NSCameraUsageDescription"}, []string{"android.permission.CAMERA"}},
	{"microphone", []string{"NSMicrophoneUsageDescription"}, []string{"android.permission.RECORD_AUDIO"}},
	{"photos", []string{"NSPhotoLibraryUsageDescription"}, []string{
		"android.permission.READ_MEDIA_IMAGES",
		"android.permission.READ_MEDIA_VIDEO",
		"android.permission.READ_MEDIA_VISUAL_USER_SELECTED",
		"android.permission.READ_EXTERNAL_STORAGE",
	}},
	{"photos_add", []string{"NSPhotoLibraryAddUsageDescription"}, nil},
	{"location", []string{"NSLocationWhenInUseUsageDescription"}, []string{
		"android.permission.ACCESS_FINE_LOCATION",
		"android.permission.ACCESS_COARSE_LOCATION",
	}},
	{"location_always", []string{"NSLocationAlwaysAndWhenInUseUsageDescription", "NSLocationAlwaysUsageDescription"}, []string{
		"android.permission.ACCESS_BACKGROUND_LOCATION",
	}},
	{"contacts", []string{"NSContactsUsageDescription"}, []string{
		"android.permission.READ_CONTACTS",
		"android.permission.WRITE_CONTACTS",
	}},
	{"calendar", []string{"NSCalendarsFullAccessUsageDescription", "NSCalendarsWriteOnlyAccessUsageDescription", "NSCalendarsUsageDescription"}, []string{
		"android.permission.READ_CALENDAR",
		"android.permission.WRITE_CALENDAR",
	}},
	{"reminders", []string{"NSRemindersFullAccessUsageDescription", "NSRemindersUsageDescription"}, nil},
	{"bluetooth", []string{"NSBluetoothAlwaysUsageDescription", "NSBluetoothPeripheralUsageDescription"}, []string{
		"android.permission.BLUETOOTH_CONNECT",
		"android.permission.BLUETOOTH_SCAN",
		"android.permission.BLUETOOTH_ADVERTISE",
	}},
	{"motion", []string{"NSMotionUsageDescription"}, []string{"android.permission.ACTIVITY_RECOGNITION"}},
	{"speech_recognition", []string{"NSSpeechRecognitionUsageDescription"}, nil},
	{"face_id", []string{"NSFaceIDUsageDescription"}, nil},
	{"tracking", []string{"NSUserTrackingUsageDescription"}, nil},
	{"health", []string{"NSHealthShareUsageDescription", "NSHealthUpdateUsageDescription"}, []string{"android.permission.BODY_SENSORS"}},
	{"local_network", []string{"NSLocalNetworkUsageDescription"}, []string{"android.permission.NEARBY_WIFI_DEVICES"}},
	{"media_library", []string{"NSAppleMusicUsageDescription"}, []string{"android.permission.READ_MEDIA_AUDIO"}},
	{"notifications", nil, []string{"android.permission.POST_NOTIFICATIONS"}},
	{"phone", nil, []string{"android.permission.READ_PHONE_STATE", "android.permission.CALL_PHONE"}},
	{"sms", nil, []string{"android.permission.READ_SMS", "android.permission.SEND_SMS", "android.permission.RECEIVE_SMS"}},
}

// Permissions returns every permission name Sailyard knows, in a fixed order.
func Permissions() []PermissionSpec { return permissionSpecs }

// PermissionByName returns the spec for a sailyard.yaml permission name.
func PermissionByName(name string) *PermissionSpec {
	for i := range permissionSpecs {
		if permissionSpecs[i].Name == name {
			return &permissionSpecs[i]
		}
	}
	return nil
}

// PermissionForIOSKey maps an Info.plist key to a permission name.
func PermissionForIOSKey(key string) string {
	for _, s := range permissionSpecs {
		for _, k := range s.IOSKeys {
			if k == key {
				return s.Name
			}
		}
	}
	return ""
}

// PermissionForAndroid maps an Android permission to a permission name.
func PermissionForAndroid(perm string) string {
	perm = normalizeAndroidPermission(perm)
	for _, s := range permissionSpecs {
		for _, p := range s.Android {
			if p == perm {
				return s.Name
			}
		}
	}
	return ""
}

// normalizeAndroidPermission accepts the short form some config files use
// ("CAMERA") as well as the full one.
func normalizeAndroidPermission(p string) string {
	p = strings.TrimSpace(p)
	if p != "" && !strings.Contains(p, ".") {
		return "android.permission." + p
	}
	return p
}
