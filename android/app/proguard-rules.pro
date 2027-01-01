# WebView JS bridge: window.MiraApp is looked up by reflection, so every
# @JavascriptInterface method must survive shrinking and keep its annotation.
-keepattributes *Annotation*
-keepclassmembers class * {
    @android.webkit.JavascriptInterface <methods>;
}
-keep class com.mira.app.ui.MiraBridge { *; }
