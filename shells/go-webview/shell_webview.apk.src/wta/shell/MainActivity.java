package wta.shell;

import android.app.Activity;
import android.content.ComponentName;
import android.content.Context;
import android.content.Intent;
import android.content.pm.ApplicationInfo;
import android.content.res.AssetManager;
import android.graphics.Color;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.os.Environment;
import android.util.Log;
import android.view.View;
import android.view.ViewParent;
import android.view.ViewPropertyAnimator;
import android.view.Window;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.widget.FrameLayout;
import android.widget.TextView;
import java.io.ByteArrayOutputStream;
import java.io.File;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.net.URLConnection;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;
import org.json.JSONObject;

public class MainActivity extends Activity {
	// Fields
	private static final int REQ_MANAGE_STORAGE = 21298;
	private static final int REQ_STORAGE = 21297;
	private JSONObject cfg;
	private View splash;
	private WebView webView;

	public static void $r8$lambda$Dr5xZgR1gv2xf2F4Je4nA_nvKjQ(MainActivity var0) {
		var0.hideSplash();
	}
	static boolean access$000(MainActivity var0, String var1) {
		return var0.handleUrl(var1);
	}
	static JSONObject access$100(MainActivity var0) {
		return var0.cfg;
	}
	static void access$200(MainActivity var0) {
		var0.hideSplash();
	}
	static WebView access$300(MainActivity var0) {
		return var0.webView;
	}
	static void access$400(MainActivity var0, String var1) {
		var0.showDialog(var1);
	}
	private void createWebViewAndLoad(String var1) {
		FrameLayout var2 = new FrameLayout((Context)(this));
		WebView var3 = new WebView((Context)(this));
		this.webView = var3;
		boolean var4 = true;
		try{
			var3.getSettings().setAllowUniversalAccessFromFileURLs(var4);
			this.webView.getSettings().setAllowFileAccessFromFileURLs(var4);
		}catch(Throwable ex1){

		}
		WebSettings var5 = this.webView.getSettings();
		var5.setJavaScriptEnabled(var4);
		var5.setDomStorageEnabled(var4);
		WebView var6 = this.webView;
		MainActivity$AndroidFileBridge var7 = new MainActivity$AndroidFileBridge(this);
		var6.addJavascriptInterface(var7,"AndroidFile");
		WebView var8 = this.webView;
		MainActivity$AndroidShellBridge var9 = new MainActivity$AndroidShellBridge(this);
		var8.addJavascriptInterface(var9,"AndroidShell");
		WebView var10 = this.webView;
		MainActivity$AndroidSystemBridge var11 = new MainActivity$AndroidSystemBridge(this);
		var10.addJavascriptInterface(var11,"AndroidSystem");
		WebView var12 = this.webView;
		MainActivity$AndroidFilesBridge var13 = new MainActivity$AndroidFilesBridge(this);
		var12.addJavascriptInterface(var13,"AndroidFiles");
		WebView var14 = this.webView;
		MainActivity$AndroidClipBridge var15 = new MainActivity$AndroidClipBridge(this);
		var14.addJavascriptInterface(var15,"AndroidClip");
		WebView var16 = this.webView;
		MainActivity$AndroidIntentBridge var17 = new MainActivity$AndroidIntentBridge(this);
		var16.addJavascriptInterface(var17,"AndroidIntent");
		WebView var18 = this.webView;
		MainActivity$5 var19 = new MainActivity$5(this);
		var18.addJavascriptInterface(var19,"AndroidPrint");
		WebView var20 = this.webView;
		int var21 = -1;
		FrameLayout.LayoutParams var22 = new FrameLayout.LayoutParams(var21,var21);
		var2.addView(var20,var22);
		this.setContentView(var2);
		this.webView.loadUrl(var1);
	}
	private void extractAssetsDir(String var1, String var2) throws IOException {
		File var3 = new File((String)(var2));
		var3.mkdirs();
		String[] var4 = this.getAssets().list(var1);
		if (((var4) != (null)) && ((var4.length) != (0))){
			int var5 = var4.length;
			int var6 = 0;
			int var7 = var6;
			LOOP_1:
			do{
				if ((var7) < (var5)){
					String var8 = var4[var7];
					StringBuilder var9 = new StringBuilder();
					var9.append(var1);
					String var10 = "/";
					var9.append(var10);
					var9.append(var8);
					String var11 = var9.toString();
					String[] var12 = this.getAssets().list(var11);
					if (((var12) != (null)) && ((var12.length) > (0))){
						StringBuilder var13 = new StringBuilder();
						var13.append(var2);
						var13.append(var10);
						var13.append(var8);
						this.extractAssetsDir(var11,var13.toString());
						var7++;
						continue;
					}else{
						File var14 = new File((File)(var3),(String)(var8));
						InputStream var15 = this.getAssets().open(var11);
						try{
							FileOutputStream var16 = new FileOutputStream(var14);
							int var17 = 8192;
							try{
								byte[] var18 = new byte[var17];
								do{
									int var19 = var15.read(var18);
									if ((var19) > (0)){
										var16.write(var18,var6,var19);
										continue;
									}else{
										break;
									}
								} while (true);
								var16.close();
								if ((var15) != (null)){
									var15.close();
									var7++;
									continue LOOP_1;
								}else{
									var7++;
									continue LOOP_1;
								}
							}catch(Throwable var26){
								try{
									var16.close();
								}catch(Throwable var27){
									try{
										var26.addSuppressed(var27);
									}catch(Throwable var24){
										if ((var15) != (null)){
											try{
												var15.close();
											}catch(Throwable var25){
												var24.addSuppressed(var25);
											}
										}
										throw var24;
									}
								}
								throw var26;
							}
						}catch(Throwable ex1){

						}
					}
				}else{
					break;
				}
			} while (true);
		}
	}
	private boolean handleUrl(String var1) {
		JSONObject var2 = this.cfg;
		String var3 = "externalLinks";
		String var4 = "browser";
		String var5 = var2.optString(var3,var4);
		JSONObject var6 = this.cfg;
		String var7 = "url";
		String var8 = Uri.parse(var6.optString(var7,"")).getHost();
		String var9 = Uri.parse(var1).getHost();
		boolean var10 = false;
		if (((var8) != (null)) && (var8.equals(var9))){
			return var10;
		}else{
			if ("webview".equals(var5)){
				return var10;
			}else{
				if ((!(var4.equals((Object)(var5)))) && (!("ask".equals(var5)))){
					return var10;
				}else{
					try{
						String var11 = "android.intent.action.VIEW";
						Uri var12 = Uri.parse(var1);
						Intent var13 = new Intent(var11,var12);
						this.startActivity(var13);
					}catch(Exception ex1){

					}
					return (((1) & 1) != 0);
				}
			}
		}
	}
	private void hideSplash() {
		View var1 = this.splash;
		if ((var1) == (null)){
			return;
		}else{
			ViewPropertyAnimator var2 = var1.animate();
			ViewPropertyAnimator var3 = var2.alpha(0F);
			ViewPropertyAnimator var4 = var3.setDuration(200L);
			var4.withEndAction(new MainActivity$$ExternalSyntheticLambda2(this));
			return;
		}
	}
	private JSONObject readConfig() {
		;
		try{
			AssetManager var1 = this.getAssets();
			InputStream var2 = var1.open("app_config.json");
			ByteArrayOutputStream var3 = new ByteArrayOutputStream();
			int var4 = 4096;
			byte[] var5 = new byte[var4];
			do{
				int var6 = var2.read(var5);
				if ((var6) > (0)){
					var3.write(var5,0,var6);
					continue;
				}else{
					break;
				}
			} while (true);
			var2.close();
			String var7 = var3.toString("UTF-8");
			JSONObject var8 = new JSONObject(var7);
			return var8;
		}catch(Exception ex2){
			try{
				JSONObject var9 = new JSONObject();
				String var10 = "url";
				String var11 = "about:blank";
				var9.put(var10,var11);
				return var9;
			}catch(Exception ex1){
				return new JSONObject();
			}
		}
	}
	private void requestRuntimeStorage() {
		ArrayList var1 = new ArrayList();
		String var2 = "android.permission.READ_EXTERNAL_STORAGE";
		if ((this.checkSelfPermission(var2)) != (0)){
			var1.add(var2);
		}
		String var3 = "android.permission.WRITE_EXTERNAL_STORAGE";
		if ((this.checkSelfPermission(var3)) != (0)){
			var1.add(var3);
		}
		boolean var4 = ((java.util.List)(var1)).isEmpty();
		String var5 = "MainActivity";
		if (!(var4)){
			String var6 = "requesting runtime: ";
			StringBuilder var7 = new StringBuilder((String)(var6));
			var7.append((Object)(var1));
			Log.e(var5,var7.toString());
			int var8 = 0;
			String[] var9 = new String[var8];
			String[] var10 = ((String[])(var1.toArray(var9)));
			this.requestPermissions(var10,21297);
			return;
		}else{
			Log.e(var5,"runtime storage already granted");
			return;
		}
	}
	private void showDialog(String var1) {
		this.runOnUiThread(new MainActivity$8(this,var1));
	}
	private void showText(String var1) {
		TextView var2 = new TextView((Context)(this));
		var2.setText(var1);
		var2.setTextColor(-1);
		var2.setGravity(17);
		var2.setBackgroundColor(-15066598);
		this.setContentView(var2);
	}
	private void showToast(String var1) {
		this.runOnUiThread(new MainActivity$6(this,var1));
	}
	private void startGoServer() {
		String var1 = "startGoServer: launching GoService";
		String var2 = "MainActivity";
		Log.e(var2,var1);
		JSONObject var3 = this.cfg;
		JSONObject var4 = var3.optJSONObject("goAppConfig");
		if ((var4) == (null)){
			Log.e(var2,"goAppConfig missing in app_config.json");
			this.showText("goAppConfig missing");
			return;
		}else{
			String var5 = "binaryName";
			String var6 = var4.optString(var5,"");
			String var7 = "port";
			int var8 = var4.optInt(var7,0);
			if ((var8) <= (0)){
				var8 = 19000;
			}
			if (var6.isEmpty()){
				String var9 = "binaryName empty";
				Log.e(var2,var9);
				this.showText(var9);
				return;
			}else{
				String var10 = "go: binary=";
				StringBuilder var11 = new StringBuilder((String)(var10));
				var11.append(var6);
				var11.append(" port=");
				var11.append(var8);
				Log.e(var2,var11.toString());
				File var12 = this.getFilesDir();
				String var13 = "go_app";
				File var14 = new File((File)(var12),(String)(var13));
				String var15 = var14.getAbsolutePath();
				MainActivity$$ExternalSyntheticLambda6 var16 = new MainActivity$$ExternalSyntheticLambda6(this,var15,var6,var8);
				String var17 = "go-extract";
				Thread var18 = new Thread((Runnable)(var16),(String)(var17));
				var18.start();
				return;
			}
		}
	}
	private void startMtapiServer() {
		MainActivity$7 var1 = new MainActivity$7(this);
		Thread var2 = new Thread((Runnable)(var1));
		var2.start();
	}
	private void startNodeServer() {
		String var1 = "nodejs_app";
		String var2 = "extract start: ";
		String var3 = "startNodeServer: launching NodeService";
		String var4 = "MainActivity";
		Log.e(var4,var3);
		try{
			File var5 = this.getFilesDir();
			File var6 = new File((File)(var5),(String)(var1));
			String var7 = var6.getAbsolutePath();
			StringBuilder var8 = new StringBuilder((String)(var2));
			var8.append(var7);
			Log.e(var4,var8.toString());
			this.extractAssetsDir(var1,var7);
			String var9 = "extract done";
			Log.e(var4,var9);
			JSONObject var10 = this.cfg;
			JSONObject var11 = var10.optJSONObject("nodejsConfig");
			String var12 = "entryFile";
			String var13 = "port";
			int var14 = 19000;
			String var15 = "index.js";
			int var16;
			if ((var11) != (null)){
				var16 = var11.optInt(var13,var14);
				var15 = var11.optString(var12,var15);
			}else{
				var16 = var14;
			}
			if ((var16) > (0)){
				var14 = var16;
			}
			String var17 = "config: port=";
			StringBuilder var18 = new StringBuilder((String)(var17));
			var18.append(var14);
			var18.append(" entry=");
			var18.append(var15);
			Log.e(var4,var18.toString());
			Class var19 = NodeService.class;
			Intent var20 = new Intent((Context)(this),var19);
			var20.putExtra("projectDir",var7);
			var20.putExtra(var12,var15);
			var20.putExtra(var13,var14);
			int var21 = Build.VERSION.SDK_INT;
			if ((var21) >= (26)){
				this.startForegroundService(var20);
			}else{
				this.startService(var20);
			}
			Log.e(var4,"NodeService started");
			MainActivity$$ExternalSyntheticLambda7 var22 = new MainActivity$$ExternalSyntheticLambda7(this,var14);
			String var23 = "node-readiness";
			Thread var24 = new Thread((Runnable)(var22),(String)(var23));
			var24.start();
			return;
		}catch(Exception var7_1){
			Log.e(var4,"extract failed",(Throwable)(var7_1));
			this.showText("Extract failed");
			return;
		}
	}
	void lambda$hideSplash$6$wta_shell_MainActivity() {
		View var1 = this.splash;
		if (((var1) != (null)) && (var1.getParent() instanceof FrameLayout)){
			FrameLayout var2 = ((FrameLayout)(this.splash.getParent()));
			var2.removeView(this.splash);
		}
		this.splash = null;
	}
	void lambda$startGoServer$3$wta_shell_MainActivity(String var1) {
		this.createWebViewAndLoad(var1);
	}
	void lambda$startGoServer$4$wta_shell_MainActivity() {
		this.showText("Go timeout");
	}
	void lambda$startGoServer$5$wta_shell_MainActivity(String var1, String var2, int var3) {
try {
		String var4 = "MainActivity";
		String var5 = "http://127.0.0.1:";
		String var6 = "extract go_app: ";
		StringBuilder var11 = null;
		try{
			StringBuilder var7 = new StringBuilder((String)(var6));
			var7.append(var1);
			Log.e(var4,var7.toString());
			this.extractAssetsDir("go_app",var1);
			Log.e(var4,"extract done");
			Class var8 = GoService.class;
			Intent var9 = new Intent((Context)(this),var8);
			var9.putExtra("projectDir",var1);
			var9.putExtra("binaryName",var2);
			var9.putExtra("port",var3);
			int var10 = Build.VERSION.SDK_INT;
			if ((var10) >= (26)){
				this.startForegroundService(var9);
			}else{
				this.startService(var9);
			}
			Log.e(var4,"GoService started");
			var11 = new StringBuilder((String)(var5));
			var11.append(var3);
			var11.append("/");
		}catch(Throwable ex4){

		}
		String var12 = var11.toString();
		int var13 = 0;
		do{
			if ((var13) < (120)){
				try{
					HttpURLConnection var14 = ((HttpURLConnection)(new URL(var12).openConnection()));
					int var15 = 200;
					var14.setConnectTimeout(var15);
					var14.setReadTimeout(var15);
					var14.connect();
					int var16 = var14.getResponseCode();
					var14.disconnect();
					if ((var16) > (0)){
						StringBuilder var17 = new StringBuilder();
						var17.append("go server ready on ");
						var17.append(var3);
						Log.e(var4,var17.toString());
						this.runOnUiThread(new MainActivity$$ExternalSyntheticLambda0(this,var12));
						break;
					}
				}catch(Exception ex2){

				}catch(Throwable ex3){

				}
				long var18 = 500L;
				try{
					Thread.sleep(var18);
					var13++;
				}catch(InterruptedException ex1){

				}catch(Throwable var13_1){
					Log.e(var4,"startGoServer error",var13_1);
				}
				continue;
			}else{
				this.runOnUiThread(new MainActivity$$ExternalSyntheticLambda1(this));
				break;
			}
		} while (true);

} catch (java.lang.Throwable jdec$escape$0) {
throw jdec$rethrow$0(jdec$escape$0);
}
	}
	void lambda$startNodeServer$0$wta_shell_MainActivity(String var1) {
		this.createWebViewAndLoad(var1);
	}
	void lambda$startNodeServer$1$wta_shell_MainActivity() {
		this.showText("Node timeout");
	}
	void lambda$startNodeServer$2$wta_shell_MainActivity(int var1) {
try {
		String var2 = "http://127.0.0.1:";
		StringBuilder var3 = new StringBuilder((String)(var2));
		var3.append(var1);
		var3.append("/");
		String var4 = var3.toString();
		int var5 = 0;
		while ((var5) < (120)){
			try{
				HttpURLConnection var6 = ((HttpURLConnection)(new URL(var4).openConnection()));
				int var7 = 200;
				var6.setConnectTimeout(var7);
				var6.setReadTimeout(var7);
				var6.connect();
				int var8 = var6.getResponseCode();
				var6.disconnect();
				if ((var8) > (0)){
					String var9 = "MainActivity";
					StringBuilder var10 = new StringBuilder();
					var10.append("server ready on ");
					var10.append(var1);
					Log.e(var9,var10.toString());
					this.runOnUiThread(new MainActivity$$ExternalSyntheticLambda4(this,var4));
				}
			}catch(Exception ex2){

			}
			return;
		}
		this.runOnUiThread(new MainActivity$$ExternalSyntheticLambda5(this));

} catch (java.lang.Throwable jdec$escape$0) {
throw jdec$rethrow$0(jdec$escape$0);
}
	}
	protected void onActivityResult(int var1, int var2, Intent var3) {
		super.onActivityResult(var1,var2,var3);
		if ((var1) == (21298)){
			boolean var4 = Environment.isExternalStorageManager();
			String var5 = "MANAGE_EXTERNAL_STORAGE result: ";
			StringBuilder var6 = new StringBuilder((String)(var5));
			var6.append(var4);
			Log.e("MainActivity",var6.toString());
			if (!(var4)){
				this.requestRuntimeStorage();
			}else{
				return;
			}
		}
	}
	public void onBackPressed() {
		WebView var1 = this.webView;
		if (((var1) != (null)) && (var1.canGoBack())){
			this.webView.goBack();
			return;
		}else{
			super.onBackPressed();
			return;
		}
	}
	protected void onCreate(Bundle var1) {
		super.onCreate(var1);
		String var2 = "onCreate started";
		String var3 = "MainActivity";
		Log.e(var3,var2);
		JSONObject var4 = this.readConfig();
		this.cfg = var4;
		String var5 = "config loaded: appType=";
		StringBuilder var6 = new StringBuilder((String)(var5));
		JSONObject var7 = this.cfg;
		String var8 = "appType";
		String var9 = "WEB";
		var6.append(var7.optString(var8,var9));
		Log.e(var3,var6.toString());
		JSONObject var10 = this.cfg;
		String var11 = "orientation";
		String var12 = var10.optString(var11,"auto");
		boolean var13 = "portrait".equals(var12);
		int var14 = 0;
		int var15 = 1;
		if (var13){
			this.setRequestedOrientation(var15);
		}else{
			if ("landscape".equals(var12)){
				this.setRequestedOrientation(var14);
			}
		}
		JSONObject var16 = this.cfg;
		if (var16.optBoolean("hideStatusBar",(((var14) & 1) != 0))){
			Window var17 = this.getWindow();
			int var18 = 1024;
			var17.setFlags(var18,var18);
		}
		String var19 = this.cfg.optString(var8,var9);
		boolean var20 = "NODEJS_APP".equals(var19);
		int var21 = 17;
		int var22 = -15066598;
		int var23 = -1;
		if (var20){
			TextView var24 = new TextView((Context)(this));
			var24.setText((CharSequence)("Starting Node.js..."));
			var24.setTextColor(var23);
			var24.setGravity(var21);
			var24.setBackgroundColor(var22);
			this.setContentView(var24);
			this.startNodeServer();
			return;
		}else{
			if ("GO_APP".equals(var19)){
				TextView var25 = new TextView((Context)(this));
				var25.setText((CharSequence)("Starting Go server..."));
				var25.setTextColor(var23);
				var25.setGravity(var21);
				var25.setBackgroundColor(var22);
				this.setContentView(var25);
				this.startGoServer();
				return;
			}else{
				String var26 = this.getApplicationInfo().nativeLibraryDir;
				String var27 = "libmtapi-server.so";
				File var28 = new File((String)(var26),(String)(var27));
				if (!(var28.exists())){
					JSONObject var29 = this.cfg;
					if (var29.optBoolean("mtapi",(((var14) & 1) != 0))){
						this.startMtapiServer();
					}
				}else{
					this.startMtapiServer();
				}
				FrameLayout var30 = new FrameLayout((Context)(this));
				WebView var31 = new WebView((Context)(this));
				this.webView = var31;
				try{
					var31.getSettings().setAllowUniversalAccessFromFileURLs((((var15) & 1) != 0));
					this.webView.getSettings().setAllowFileAccessFromFileURLs((((var15) & 1) != 0));
				}catch(Throwable ex4){

				}
				WebSettings var32 = this.webView.getSettings();
				JSONObject var33 = this.cfg;
				var32.setJavaScriptEnabled(var33.optBoolean("javaScriptEnabled",(((var15) & 1) != 0)));
				JSONObject var34 = this.cfg;
				var32.setDomStorageEnabled(var34.optBoolean("domStorageEnabled",(((var15) & 1) != 0)));
				JSONObject var35 = this.cfg;
				var32.setBuiltInZoomControls(var35.optBoolean("zoomEnabled",(((var14) & 1) != 0)));
				var32.setDisplayZoomControls((((var14) & 1) != 0));
				var32.setLoadWithOverviewMode((((var15) & 1) != 0));
				var32.setUseWideViewPort((((var15) & 1) != 0));
				var32.setJavaScriptCanOpenWindowsAutomatically((((var15) & 1) != 0));
				var32.setMediaPlaybackRequiresUserGesture((((var14) & 1) != 0));
				var32.setSupportMultipleWindows((((var14) & 1) != 0));
				try{
					var32.setAllowFileAccessFromFileURLs((((var15) & 1) != 0));
					var32.setAllowUniversalAccessFromFileURLs((((var15) & 1) != 0));
				}catch(Throwable ex3){

				}
				var32.setAllowFileAccess((((var15) & 1) != 0));
				var32.setAllowContentAccess((((var15) & 1) != 0));
				try{
					var32.setAllowFileAccessFromFileURLs((((var15) & 1) != 0));
					var32.setAllowUniversalAccessFromFileURLs((((var15) & 1) != 0));
				}catch(Throwable ex2){

				}
				JSONObject var36 = this.cfg;
				String var37 = "userAgent";
				String var38 = var36.optString(var37,"");
				if (!(var38.isEmpty())){
					var32.setUserAgentString(var38);
				}
				JSONObject var39 = this.cfg;
				if (var39.optBoolean("clearCacheOnLaunch",(((var14) & 1) != 0))){
					this.webView.clearCache((((var15) & 1) != 0));
					this.webView.clearHistory();
				}
				int var40 = Build.VERSION.SDK_INT;
				if ((var40) >= (29)){
					JSONObject var41 = this.cfg;
					String var42 = "darkMode";
					String var43 = var41.optString(var42,"system");
					if ("dark".equals(var43)){
						var32.setForceDark(2);
					}else{
						if ("light".equals(var43)){
							var32.setForceDark(var14);
						}
					}
				}
				WebView var44 = this.webView;
				var44.setWebViewClient(new MainActivity$1(this));
				WebView var45 = this.webView;
				var45.setWebChromeClient(new MainActivity$2(this));
				WebView var46 = this.webView;
				MainActivity$AndroidFileBridge var47 = new MainActivity$AndroidFileBridge(this);
				String var48 = "AndroidFile";
				var46.addJavascriptInterface(var47,var48);
				WebView var49 = this.webView;
				MainActivity$AndroidShellBridge var50 = new MainActivity$AndroidShellBridge(this);
				String var51 = "AndroidShell";
				var49.addJavascriptInterface(var50,var51);
				WebView var52 = this.webView;
				MainActivity$AndroidSystemBridge var53 = new MainActivity$AndroidSystemBridge(this);
				String var54 = "AndroidSystem";
				var52.addJavascriptInterface(var53,var54);
				WebView var55 = this.webView;
				MainActivity$AndroidFilesBridge var56 = new MainActivity$AndroidFilesBridge(this);
				String var57 = "AndroidFiles";
				var55.addJavascriptInterface(var56,var57);
				WebView var58 = this.webView;
				MainActivity$AndroidClipBridge var59 = new MainActivity$AndroidClipBridge(this);
				String var60 = "AndroidClip";
				var58.addJavascriptInterface(var59,var60);
				WebView var61 = this.webView;
				MainActivity$AndroidIntentBridge var62 = new MainActivity$AndroidIntentBridge(this);
				String var63 = "AndroidIntent";
				var61.addJavascriptInterface(var62,var63);
				WebView var64 = this.webView;
				MainActivity$3 var65 = new MainActivity$3(this);
				var64.addJavascriptInterface(var65,"AndroidPrint");
				WebView var66 = this.webView;
				var30.addView(var66,new FrameLayout.LayoutParams(var23,var23));
				JSONObject var67 = this.cfg;
				JSONObject var68 = var67.optJSONObject("splash");
				if (((var68) != (null)) && (var68.optBoolean("enabled",(((var14) & 1) != 0)))){
					FrameLayout var69 = new FrameLayout((Context)(this));
					try{
						String var70 = "color";
						var69.setBackgroundColor(Color.parseColor(var68.optString(var70,"#1a1a1a")));
					}catch(Exception ex1){
						var69.setBackgroundColor(var22);
					}
					var30.addView(var69,new FrameLayout.LayoutParams(var23,var23));
					this.splash = var69;
					String var71 = "duration";
					long var72 = var68.optLong(var71,1000L);
					long var73 = 0L;
					long var74 = var72;
					long var75 = var73;
					if ((((var74 > var75) ? 1 : ((var74 == var75) ? 0 : -1))) > (0)){
						var69.postDelayed(new MainActivity$$ExternalSyntheticLambda3(this),var72);
					}
				}
				this.setContentView(var30);
				WebView var76 = this.webView;
				var76.addJavascriptInterface(new MainActivity$AndroidFileBridge(this),var48);
				WebView var77 = this.webView;
				var77.addJavascriptInterface(new MainActivity$AndroidShellBridge(this),var51);
				WebView var78 = this.webView;
				var78.addJavascriptInterface(new MainActivity$AndroidSystemBridge(this),var54);
				WebView var79 = this.webView;
				var79.addJavascriptInterface(new MainActivity$AndroidFilesBridge(this),var57);
				WebView var80 = this.webView;
				var80.addJavascriptInterface(new MainActivity$AndroidClipBridge(this),var60);
				WebView var81 = this.webView;
				var81.addJavascriptInterface(new MainActivity$AndroidIntentBridge(this),var63);
				WebView var82 = this.webView;
				MainActivity$4 var83 = new MainActivity$4(this);
				var82.addJavascriptInterface(var83,"AndroidLogcat");
				JSONObject var84 = this.cfg;
				String var85 = "url";
				String var86 = "about:blank";
				String var87 = var84.optString(var85,var86);
				if ((var86.equals((Object)(var87))) && (!((!("HTML".equals(var19))) && (!("FRONTEND".equals(var19)))))){
					JSONObject var88 = this.cfg;
					JSONObject var89 = var88.optJSONObject("htmlConfig");
					String var90 = "index.html";
					if ((var89) != (null)){
						var90 = var89.optString("entryFile",var90);
					}
					String var91 = "file:///android_asset/html/";
					StringBuilder var92 = new StringBuilder((String)(var91));
					var92.append(var90);
					var87 = var92.toString();
					String var93 = "HTML mode: loading ";
					StringBuilder var94 = new StringBuilder((String)(var93));
					var94.append(var87);
					Log.i(var3,var94.toString());
				}
				this.webView.loadUrl(var87);
				return;
			}
		}
	}
	public void onRequestPermissionsResult(int var1, String[] var2, int[] var3) {
		super.onRequestPermissionsResult(var1,var2,var3);
		if ((var1) == (21297)){
			int var4 = var3.length;
			int var5 = 0;
			int var6 = var5;
			do{
				if ((var6) < (var4)){
					if ((var3[var6]) != (0)){
						break;
					}else{
						var6++;
						continue;
					}
				}else{
					var5 = 1;
					break;
				}
			} while (true);
			String var7 = "storage perms: granted=";
			StringBuilder var8 = new StringBuilder((String)(var7));
			var8.append((((var5) & 1) != 0));
			var8.append(" results=");
			var8.append(Arrays.toString(var3));
			Log.e("MainActivity",var8.toString());
		}
	}
	private static <E extends java.lang.Throwable> java.lang.RuntimeException jdec$rethrow$0(java.lang.Throwable failure) throws E {throw (E) failure;}
}