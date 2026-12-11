package wta.shell;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.Service;
import android.content.Context;
import android.content.Intent;
import android.content.pm.ApplicationInfo;
import android.os.Build;
import android.os.IBinder;
import android.system.Os;
import android.util.Log;
import com.webtoapp.core.nodejs.NodeBridge;
import java.io.File;
import java.io.FileWriter;

public class NodeService extends Service {
	// Fields
	private static final String CHANNEL_ID = "wta_node";
	private static final int NOTIF_ID = 22350;
	private static final String TAG = "NodeService";
	private volatile boolean running;

	static  {
		String var0 = "NodeService";
		try{
			System.loadLibrary("node_bridge");
			String var1 = "libnode_bridge.so loaded";
			Log.i(var0,var1);
		}catch(UnsatisfiedLinkError var1_1){
			String var2 = "loadLibrary node_bridge failed: ";
			StringBuilder var3 = new StringBuilder((String)(var2));
			var3.append(var1_1.getMessage());
			Log.e(var0,var3.toString());
		}
	}
	public NodeService() {
		boolean var1 = false;
		this.running = var1;
	}
	private Notification buildNotification() {
		int var1 = Build.VERSION.SDK_INT;
		Notification.Builder var3;
		if ((var1) >= (26)){
			String var2 = "wta_node";
			var3 = new Notification.Builder((Context)(this),var2);
		}else{
			var3 = new Notification.Builder((Context)(this));
		}
		Notification.Builder var4 = var3.setContentTitle((CharSequence)("Node.js"));
		Notification.Builder var5 = var4.setContentText((CharSequence)("Running"));
		Notification.Builder var6 = var5.setSmallIcon(17301628);
		return var6.setOngoing((((1) & 1) != 0)).build();
	}
	private void createChannel() {
		int var1 = Build.VERSION.SDK_INT;
		if ((var1) >= (26)){
			NotificationManager var2 = ((NotificationManager)(this.getSystemService(NotificationManager.class)));
			if ((var2) != (null)){
				String var3 = "Node.js";
				int var4 = 2;
				String var5 = "wta_node";
				NotificationChannel var6 = new NotificationChannel(var5,var3,var4);
				var2.createNotificationChannel(var6);
			}else{
				return;
			}
		}
	}
	private void runNode(String var1, String var2, int var3) {
try {
		String var4 = "NodeService";
		String var5 = "nativeStartNode returned: ";
		String var6 = "env set: PORT=";
		String var7 = "bootstrap: ";
		String var8 = "'use strict';\nprocess.on('uncaughtException', function(e) { console.error('[wta] uncaughtException:', e && (e.stack || e.message) || e); });\nprocess.on('unhandledRejection', function(r) { console.error('[wta] unhandledRejection:', r && (r.stack || r.message) || r); });\nprocess.exit = function(c) { console.error('[wta] process.exit(' + c + ') intercepted'); };\nsetInterval(function() {}, 60000);\ntry { require(\"";
		String var9 = "libnode loaded: ";
		String var10 = "loading libnode: ";
		try{
			StringBuilder var11 = new StringBuilder();
			var11.append(this.getApplicationInfo().nativeLibraryDir);
			var11.append("/libnode.so");
			String var12 = var11.toString();
			StringBuilder var13 = new StringBuilder((String)(var10));
			var13.append(var12);
			Log.e(var4,var13.toString());
			if (!(NodeBridge.nativeLoadNode(var12))){
				Log.e(var4,"nativeLoadNode failed");
				return;
			}else{
				StringBuilder var14 = new StringBuilder((String)(var9));
				var14.append(var12);
				Log.e(var4,var14.toString());
				String var15 = ".wta_bootstrap.cjs";
				File var16 = new File((String)(var1),(String)(var15));
				String var17 = new File((String)(var1),(String)(var2)).getAbsolutePath();
				String var18 = "\\";
				String var19 = var17.replace((CharSequence)(var18),(CharSequence)("\\\\"));
				String var20 = "\"";
				String var21 = var19.replace((CharSequence)(var20),(CharSequence)("\\\""));
				StringBuilder var22 = new StringBuilder((String)(var8));
				var22.append(var21);
				var22.append("\"); } catch (e) { console.error('[wta] entry failed:', e && (e.stack || e.message) || e); }\n");
				this.writeFile(var16,var22.toString());
				StringBuilder var23 = new StringBuilder((String)(var7));
				var23.append(var16.getAbsolutePath());
				Log.e(var4,var23.toString());
				String var24 = "HOME";
				this.setEnv(var24,this.getFilesDir().getAbsolutePath());
				String var25 = "TMPDIR";
				this.setEnv(var25,this.getCacheDir().getAbsolutePath());
				String var26 = "NODE_ENV";
				this.setEnv(var26,"production");
				String var27 = "HOST";
				this.setEnv(var27,"127.0.0.1");
				String var28 = "NODE_PATH";
				String var29 = "node_modules";
				File var30 = new File((String)(var1),(String)(var29));
				this.setEnv(var28,var30.getAbsolutePath());
				String var31 = "PORT";
				this.setEnv(var31,String.valueOf(var3));
				StringBuilder var32 = new StringBuilder((String)(var6));
				var32.append(var3);
				Log.e(var4,var32.toString());
				String var33 = "node";
				String var34 = var16.getAbsolutePath();
				String[] var35 = new String[]{var33,var34};
				String[] var36 = var35;
				NodeService$1 var37 = new NodeService$1(this);
				boolean var38 = true;
				this.running = var38;
				Log.e(var4,"calling nativeStartNode...");
				int var39 = NodeBridge.nativeStartNode(var36,var37);
				boolean var40 = false;
				this.running = var40;
				StringBuilder var41 = new StringBuilder((String)(var5));
				var41.append(var39);
				String var42 = var41.toString();
				Log.e(var4,var42);
				return;
			}
		}catch(Throwable var20_1){
			Log.e(var4,"NodeService fatal",var20_1);
			return;
		}

} catch (java.lang.Throwable jdec$escape$0) {
throw jdec$rethrow$0(jdec$escape$0);
}
	}
	private void setEnv(String var1, String var2) {
		boolean var3 = true;
		try{
			Os.setenv(var1,var2,var3);
			return;
		}catch(Throwable var4){
			String var4_1 = "setenv ";
			StringBuilder var5 = new StringBuilder((String)(var4_1));
			var5.append(var1);
			var5.append(" failed: ");
			var5.append(var4.getMessage());
			Log.w("NodeService",var5.toString());
			return;
		}
	}
	private void writeFile(File var1, String var2) throws Exception {
		FileWriter var3 = new FileWriter(var1);
		try{
			var3.write(var2);
		}catch(Throwable var5){
			try{
				var3.close();
			}catch(Throwable var6){
				var5.addSuppressed(var6);
			}
			throw var5;
		}
		var3.close();
	}
	void lambda$onStartCommand$0$wta_shell_NodeService(String var1, String var2, int var3) {
		this.runNode(var1,var2,var3);
	}
	public IBinder onBind(Intent var1) {
		return null;
	}
	public void onCreate() {
		super.onCreate();
		this.createChannel();
	}
	public void onDestroy() {
		super.onDestroy();
		String var1 = "NodeService";
		Log.e(var1,"onDestroy");
	}
	public int onStartCommand(Intent var1, int var2, int var3) {
		String var4 = "NodeService";
		try{
			int var5 = Build.VERSION.SDK_INT;
			int var6 = 29;
			int var7 = 22350;
			if ((var5) >= (var6)){
				Notification var8 = this.buildNotification();
				this.startForeground(var7,var8,1073741824);
			}else{
				this.startForeground(var7,this.buildNotification());
			}
		}catch(Throwable var6_1){
			Log.e(var4,"startForeground failed",var6_1);
		}
		String var9 = var1.getStringExtra("projectDir");
		String var10 = var1.getStringExtra("entryFile");
		String var11 = "port";
		int var12 = var1.getIntExtra(var11,19000);
		if ((var9) == (null)){
			Log.e(var4,"projectDir is null");
			this.stopSelf();
			return 2;
		}else{
			NodeService$$ExternalSyntheticLambda0 var13 = new NodeService$$ExternalSyntheticLambda0(this,var9,var10,var12);
			String var14 = "NodeJS-Runtime";
			Thread var15 = new Thread((Runnable)(var13),(String)(var14));
			var15.start();
			return 1;
		}
	}
	private static <E extends java.lang.Throwable> java.lang.RuntimeException jdec$rethrow$0(java.lang.Throwable failure) throws E {throw (E) failure;}
}