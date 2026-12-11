package wta.shell;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.Service;
import android.content.Context;
import android.content.Intent;
import android.os.Build;
import android.os.IBinder;
import android.system.Os;
import android.util.Log;
import java.io.BufferedReader;
import java.io.File;
import java.io.InputStream;
import java.io.InputStreamReader;
import java.io.Reader;

public class GoService extends Service {
	// Fields
	private static final String CHANNEL_ID = "wta_go";
	private static final int NOTIF_ID = 22343;
	private static final String TAG = "GoService";
	private volatile boolean running;

	public GoService() {
		boolean var1 = false;
		this.running = var1;
	}
	private Notification buildNotification() {
		int var1 = Build.VERSION.SDK_INT;
		Notification.Builder var3;
		if ((var1) >= (26)){
			String var2 = "wta_go";
			var3 = new Notification.Builder((Context)(this),var2);
		}else{
			var3 = new Notification.Builder((Context)(this));
		}
		Notification.Builder var4 = var3.setContentTitle((CharSequence)("Go server"));
		Notification.Builder var5 = var4.setContentText((CharSequence)("Running"));
		Notification.Builder var6 = var5.setSmallIcon(17301628);
		return var6.setOngoing((((1) & 1) != 0)).build();
	}
	private void createChannel() {
		int var1 = Build.VERSION.SDK_INT;
		if ((var1) >= (26)){
			NotificationManager var2 = ((NotificationManager)(this.getSystemService(NotificationManager.class)));
			if ((var2) != (null)){
				String var3 = "Go server";
				int var4 = 2;
				String var5 = "wta_go";
				NotificationChannel var6 = new NotificationChannel(var5,var3,var4);
				var2.createNotificationChannel(var6);
			}else{
				return;
			}
		}
	}
	private void runGo(String var1, String var2, int var3) {
try {
		String var4 = "GoService";
		String var5 = "env: PORT=";
		String var6 = "spawned: ";
		String var7 = "127.0.0.1:";
		String var8 = "setenv failed: ";
		String var9 = "chmod failed: ";
		String var10 = "binary not found: ";
		String var11 = "binary: ";
		try{
			String var12 = new File((String)(var1),(String)(var2)).getAbsolutePath();
			File var13 = new File((String)(var12));
			if (!(var13.exists())){
				StringBuilder var14 = new StringBuilder((String)(var10));
				var14.append(var12);
				Log.e(var4,var14.toString());
				return;
			}else{
				StringBuilder var15 = new StringBuilder((String)(var11));
				var15.append(var12);
				var15.append(" (");
				var15.append(var13.length());
				var15.append(" b)");
				String var16 = var15.toString();
				Log.e(var4,var16);
				int var17 = 493;
				String var18 = null;
				try{
					Os.chmod(var12,var17);
					var18 = "chmod 0755 ok";
				}catch(Throwable var33){
					String var20 = null;
					try{
						StringBuilder var19 = new StringBuilder((String)(var9));
						var19.append(var33.getMessage());
						var20 = var19.toString();
					}catch(Throwable var23){
						Log.e(var4,"GoService fatal",var23);
					}
					Log.w(var4,var20);
				}
				Log.e(var4,var18);
				boolean var21 = true;
				String var30 = null;
				try{
					String var22 = "PORT";
					Os.setenv(var22,String.valueOf(var3),var21);
					String var23_1 = "HOST";
					Os.setenv(var23_1,"127.0.0.1",var21);
					String var24 = "ADDR";
					StringBuilder var25 = new StringBuilder((String)(var7));
					var25.append(var3);
					Os.setenv(var24,var25.toString(),var21);
					String var26 = "HOME";
					Os.setenv(var26,this.getFilesDir().getAbsolutePath(),var21);
					String var27 = "TMPDIR";
					Os.setenv(var27,this.getCacheDir().getAbsolutePath(),var21);
					String var28 = "GIN_MODE";
					Os.setenv(var28,"release",var21);
					StringBuilder var29 = new StringBuilder((String)(var5));
					var29.append(var3);
					var30 = var29.toString();
				}catch(Throwable var38){
					try{
						StringBuilder var31 = new StringBuilder((String)(var8));
						var31.append(var38.getMessage());
						Log.w(var4,var31.toString());
					}catch(Throwable ex1){

					}
				}
				Log.e(var4,var30);
				String[] var32 = new String[]{var12};
				String[] var33_1 = var32;
				ProcessBuilder var34 = new ProcessBuilder(var33_1);
				var34.directory(new File((String)(var1)));
				var34.redirectErrorStream(var21);
				Process var35 = var34.start();
				this.running = var21;
				StringBuilder var36 = new StringBuilder((String)(var6));
				var36.append(var12);
				Log.e(var4,var36.toString());
				InputStream var37 = var35.getInputStream();
				InputStreamReader var38_1 = new InputStreamReader(var37);
				BufferedReader var39 = new BufferedReader((Reader)(var38_1));
				try{
					do{
						String var40 = var39.readLine();
						if ((var40) != (null)){
							String var41 = "GoApp";
							Log.e(var41,var40);
							continue;
						}else{
							break;
						}
					} while (true);
					var39.close();
					int var42 = var35.waitFor();
					boolean var43 = false;
					this.running = var43;
					StringBuilder var44 = new StringBuilder();
					var44.append("go exited: ");
					var44.append(var42);
					String var45 = var44.toString();
					Log.e(var4,var45);
				}catch(Throwable var52){
					try{
						var39.close();
					}catch(Throwable var53){
						try{
							var52.addSuppressed(var53);
						}catch(Throwable ex2){

						}
					}
					throw var52;
				}
			}
		}catch(Throwable ex3){

		}

} catch (java.lang.Throwable jdec$escape$0) {
throw jdec$rethrow$0(jdec$escape$0);
}
	}
	void lambda$onStartCommand$0$wta_shell_GoService(String var1, String var2, int var3) {
		this.runGo(var1,var2,var3);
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
		String var1 = "GoService";
		Log.e(var1,"onDestroy");
	}
	public int onStartCommand(Intent var1, int var2, int var3) {
		String var4 = "GoService";
		try{
			int var5 = Build.VERSION.SDK_INT;
			int var6 = 29;
			int var7 = 22343;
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
		String var10 = var1.getStringExtra("binaryName");
		String var11 = "port";
		int var12 = var1.getIntExtra(var11,19000);
		if (((var9) != (null)) && ((var10) != (null))){
			GoService$$ExternalSyntheticLambda0 var13 = new GoService$$ExternalSyntheticLambda0(this,var9,var10,var12);
			String var14 = "GoApp-Runtime";
			Thread var15 = new Thread((Runnable)(var13),(String)(var14));
			var15.start();
			return 1;
		}else{
			String var16 = "missing extras: projectDir=";
			StringBuilder var17 = new StringBuilder((String)(var16));
			var17.append(var9);
			var17.append(" binaryName=");
			var17.append(var10);
			Log.e(var4,var17.toString());
			this.stopSelf();
			return 2;
		}
	}
	private static <E extends java.lang.Throwable> java.lang.RuntimeException jdec$rethrow$0(java.lang.Throwable failure) throws E {throw (E) failure;}
}