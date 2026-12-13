package detect

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

const projects = "../../testdata/projects"

func TestDetect(t *testing.T) {
	cases := []struct {
		dir        string
		framework  string
		expo       bool
		name       string
		iosID      string
		androidID  string
		targetSDK  int
		sdks       []string
		permission []string
	}{
		{"swiftui-good", SwiftUI, false, "Lantern", "com.example.lantern", "", 0, []string{"sentry"}, []string{"camera"}},
		{"swiftui-bad", SwiftUI, false, "Lantern", "com.example.lantern", "", 0, []string{"admob"}, []string{"location"}},
		{"compose-good", Compose, false, "Tide Notes", "", "com.example.tidenotes", 36, []string{"sentry"}, []string{"camera", "notifications"}},
		{"compose-bad", Compose, false, "Tide Notes", "", "com.example.tidenotes", 35, []string{"posthog"}, []string{"camera", "microphone", "photos"}},
		{"flutter-good", Flutter, false, "tide_notes", "com.example.tideNotes", "com.example.tide_notes", 36, []string{"apple-sign-in", "google-sign-in", "sentry"}, []string{"microphone", "photos"}},
		{"flutter-bad", Flutter, false, "tide_notes", "com.example.tideNotes", "com.example.tide_notes", 0, []string{"firebase-analytics", "tracking-transparency"}, []string{"camera"}},
		{"rn-good", ReactNative, false, "TideNotes", "com.example.tidenotes", "com.example.tidenotes", 36, []string{"sentry"}, []string{"camera"}},
		{"rn-bad", ReactNative, false, "TideNotes", "com.example.tidenotes", "com.example.tidenotes", 35, []string{"admob", "mixpanel"}, []string{"microphone"}},
		{"expo-good", ReactNative, true, "Tide Notes", "com.example.tidenotes", "com.example.tidenotes", 36, []string{"sentry"}, []string{"camera"}},
		{"expo-bad", ReactNative, true, "Tide Notes", "com.example.tidenotes", "com.example.tidenotes", 34, []string{"admob", "tracking-transparency"}, []string{"camera", "photos"}},
		{"expo-config-only", ReactNative, true, "tide-notes", "", "", 0, nil, nil},
	}
	for _, tc := range cases {
		t.Run(tc.dir, func(t *testing.T) {
			p, err := Detect(filepath.Join(projects, tc.dir))
			if err != nil {
				t.Fatal(err)
			}
			if p.Framework != tc.framework || p.Expo != tc.expo || p.Name != tc.name {
				t.Errorf("got %s (expo %v) %q, want %s (expo %v) %q", p.Framework, p.Expo, p.Name, tc.framework, tc.expo, tc.name)
			}
			iosID, androidID, target := "", "", 0
			if p.IOS != nil {
				iosID = p.IOS.BundleID
			}
			if p.Android != nil {
				androidID, target = p.Android.ApplicationID, p.Android.TargetSDK
			}
			if iosID != tc.iosID || androidID != tc.androidID || target != tc.targetSDK {
				t.Errorf("ids %q %q targetSdk %d, want %q %q %d", iosID, androidID, target, tc.iosID, tc.androidID, tc.targetSDK)
			}
			var sdks []string
			for _, s := range p.SDKs {
				sdks = append(sdks, s.ID)
			}
			if !reflect.DeepEqual(sdks, tc.sdks) {
				t.Errorf("sdks %v, want %v", sdks, tc.sdks)
			}
			if got := permissionNames(p); !reflect.DeepEqual(got, tc.permission) {
				t.Errorf("permissions %v, want %v", got, tc.permission)
			}
		})
	}
}

func permissionNames(p *Project) []string {
	set := map[string]bool{}
	if p.IOS != nil {
		for k := range p.IOS.Keys {
			if n := PermissionForIOSKey(k); n != "" {
				set[n] = true
			}
		}
	}
	if p.Android != nil {
		for _, perm := range p.Android.Permissions {
			if n := PermissionForAndroid(perm.Name); n != "" {
				set[n] = true
			}
		}
	}
	var out []string
	for n := range set {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

func TestUnknownProject(t *testing.T) {
	p, err := Detect(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if p.Framework != "" {
		t.Errorf("empty folder detected as %q", p.Framework)
	}
}

func TestParsePlist(t *testing.T) {
	data := `<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0">
<dict>
	<key>CFBundleURLTypes</key>
	<array><dict><key>Nested</key><string>no</string></dict></array>
	<key>NSCameraUsageDescription</key>
	<string>Scan &amp; save</string>
	<key>UIRequiresFullScreen</key>
	<true/>
	<key>Extra</key>
	<dict><key>Deep</key><string>no</string></dict>
	<key>CFBundleVersion</key>
	<string>7</string>
</dict>
</plist>`
	got, err := parsePlist([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	if got["NSCameraUsageDescription"].value != "Scan & save" || got["NSCameraUsageDescription"].line != 6 {
		t.Errorf("camera key: %+v", got["NSCameraUsageDescription"])
	}
	if got["UIRequiresFullScreen"].value != "true" || got["CFBundleVersion"].value != "7" {
		t.Errorf("values after a nested dict were lost: %+v", got)
	}
	if _, ok := got["Nested"]; ok {
		t.Error("nested keys leaked to the top level")
	}
	if _, ok := got["Deep"]; ok {
		t.Error("nested keys leaked to the top level")
	}
	if _, err := parsePlist([]byte("bplist00")); err == nil {
		t.Error("binary plist should be an error")
	}
}

func TestTargetSDKForms(t *testing.T) {
	cases := []struct {
		name, app, root, toml string
		want                  int
		note                  string
	}{
		{"kts literal", "android {\n  defaultConfig {\n    targetSdk = 36\n  }\n}\n", "", "", 36, ""},
		{"groovy literal", "android {\n    targetSdkVersion 35\n}\n", "", "", 35, ""},
		{"windows line endings", "android {\r\n    targetSdk = 36\r\n}\r\n", "", "", 36, ""},
		{"ext property", "targetSdkVersion rootProject.ext.targetSdkVersion\n", "ext {\n  targetSdkVersion = 34\n}\n", "", 34, ""},
		{"kts extra", "targetSdk = rootProject.extra[\"targetSdkVersion\"] as Int\n", "", "", 0, "couldn't resolve"},
		{"catalog", "targetSdk = libs.versions.target.sdk.get().toInt()\n", "", "[versions]\ntarget-sdk = \"36\"\n", 36, ""},
		{"flutter", "targetSdk = flutter.targetSdkVersion\n", "", "", 0, "Flutter SDK"},
		{"missing", "android {}\n", "", "", 0, "isn't set"},
		{"preview is not target", "targetSdkPreview = \"Baklava\"\n", "", "", 0, "isn't set"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			write(t, filepath.Join(root, "app", "build.gradle"), tc.app)
			if tc.root != "" {
				write(t, filepath.Join(root, "build.gradle"), tc.root)
			}
			if tc.toml != "" {
				write(t, filepath.Join(root, "gradle", "libs.versions.toml"), tc.toml)
			}
			p := &Project{Root: root}
			a := readAndroidModule(p, filepath.Join(root, "app"), root)
			if a.TargetSDK != tc.want {
				t.Errorf("targetSdk %d, want %d (note: %s)", a.TargetSDK, tc.want, a.TargetSDKNote)
			}
			if tc.note != "" && !strings.Contains(a.TargetSDKNote, tc.note) {
				t.Errorf("note %q should mention %q", a.TargetSDKNote, tc.note)
			}
		})
	}
}

func TestMergedManifest(t *testing.T) {
	for _, tc := range []struct {
		name, gradle string
		want         int
		wantFile     string
	}{
		// The Gradle file is current; an old build mustn't override it.
		{"gradle wins", "targetSdk = 36", 36, "app/build.gradle.kts"},
		// Flutter's value comes from the SDK, so only the build knows it.
		{"build fills the gap", "targetSdk = flutter.targetSdkVersion", 35, "merged"},
	} {
		t.Run(tc.name, func(t *testing.T) { testMerged(t, tc.gradle, tc.want, tc.wantFile) })
	}
}

func testMerged(t *testing.T, gradleLine string, want int, wantFile string) {
	root := t.TempDir()
	write(t, filepath.Join(root, "app", "build.gradle.kts"), "android {\n  defaultConfig {\n    "+gradleLine+"\n  }\n}\n")
	write(t, filepath.Join(root, "app", "src", "main", "AndroidManifest.xml"),
		`<manifest xmlns:android="http://schemas.android.com/apk/res/android"><uses-permission android:name="android.permission.CAMERA"/></manifest>`)
	// The build output folder is created here rather than committed, since
	// build/ is ignored by git.
	merged := filepath.Join(root, "app", "build", "intermediates", "merged_manifest", "release", "processReleaseMainManifest", "AndroidManifest.xml")
	write(t, merged, `<manifest xmlns:android="http://schemas.android.com/apk/res/android">
    <uses-sdk android:minSdkVersion="26" android:targetSdkVersion="35" />
    <uses-permission android:name="android.permission.CAMERA"/>
    <uses-permission android:name="android.permission.ACCESS_FINE_LOCATION"/>
</manifest>`)
	p := &Project{Root: root}
	a := readAndroidModule(p, filepath.Join(root, "app"), root)
	if !a.Merged || a.TargetSDK != want {
		t.Errorf("merged %v targetSdk %d, want %d", a.Merged, a.TargetSDK, want)
	}
	if wantFile == "merged" {
		if !strings.Contains(a.TargetSDKAt.File, "merged_manifest") || a.TargetSDKAt.Line != 2 {
			t.Errorf("targetSdk from %s:%d, want the merged manifest, line 2", a.TargetSDKAt.File, a.TargetSDKAt.Line)
		}
	} else if a.TargetSDKAt.File != wantFile {
		t.Errorf("targetSdk from %s, want %s", a.TargetSDKAt.File, wantFile)
	}
	if loc, ok := a.HasPermission("android.permission.ACCESS_FINE_LOCATION"); !ok || !strings.Contains(loc.File, "merged_manifest") {
		t.Error("permission added by a library is missing")
	}
	if loc, ok := a.HasPermission("android.permission.CAMERA"); !ok || loc.File != "app/src/main/AndroidManifest.xml" {
		t.Errorf("the app's own permission should point at its own manifest, got %+v", loc)
	}
}

func TestPbxprojProducts(t *testing.T) {
	px := parsePbxproj([]byte(`/* Begin PBXNativeTarget section */
		productName = MyApp;
/* End PBXNativeTarget section */
/* Begin XCSwiftPackageProductDependency section */
		productName = FirebaseAnalytics;
/* End XCSwiftPackageProductDependency section */
				INFOPLIST_KEY_NSCameraUsageDescription = "Scan a \"code\"";
				PRODUCT_BUNDLE_IDENTIFIER = "com.example.app";
`))
	if !reflect.DeepEqual(px.spmProducts, []string{"FirebaseAnalytics"}) {
		t.Errorf("products %v", px.spmProducts)
	}
	if px.infoKeys["NSCameraUsageDescription"].value != `Scan a "code"` {
		t.Errorf("unquoting: %q", px.infoKeys["NSCameraUsageDescription"].value)
	}
	if px.appBundleID() != "com.example.app" {
		t.Errorf("bundle id %q", px.appBundleID())
	}
}

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
