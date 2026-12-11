package wta.shell;

import android.content.pm.ApplicationInfo;
import java.io.BufferedReader;
import java.io.File;
import java.io.InputStream;
import java.io.InputStreamReader;
import java.io.Reader;
import java.util.Map;

public class MainActivity$7 implements Runnable {
	// Fields
	final MainActivity this$0;

	MainActivity$7(final MainActivity var1) {
		this.this$0 = var1;
	}
	public void run() {
		try{
			String var1 = this.this$0.getApplicationInfo().nativeLibraryDir;
			String var2 = "libmtapi-server.so";
			File var3 = new File((String)(var1),(String)(var2));
			if (!(var3.exists())){
				MainActivity var4 = this.this$0;
				MainActivity.access$400(var4,"❌ MTAPI: Файл .so не найден!");
				return;
			}else{
				int var5 = 0;
				boolean var6 = true;
				var3.setExecutable(var6,(((var5) & 1) != 0));
				String var7 = var3.getAbsolutePath();
				String[] var8 = new String[]{var7};
				String[] var9 = var8;
				ProcessBuilder var10 = new ProcessBuilder(var9);
				Map var11 = var10.environment();
				String var12 = "MTAPI_TOKEN";
				var11.put(var12,"local-dev-token");
				Map var13 = var10.environment();
				String var14 = "PATH";
				var13.put(var14,"/system/bin:/system/xbin");
				Map var15 = var10.environment();
				String var16 = "LD_LIBRARY_PATH";
				var15.put(var16,this.this$0.getApplicationInfo().nativeLibraryDir);
				var10.redirectErrorStream(var6);
				Process var17 = var10.start();
				MainActivity var18 = this.this$0;
				MainActivity.access$400(var18,"✅ MTAPI запущен (процесс создан)");
				InputStream var19 = var17.getInputStream();
				InputStreamReader var20 = new InputStreamReader(var19);
				BufferedReader var21 = new BufferedReader((Reader)(var20));
				do{
					String var22 = var21.readLine();
					if ((var22) != (null)){
						if ((var5) < (3)){
							var5++;
							continue;
						}else{
							continue;
						}
					}else{
						break;
					}
				} while (true);
			}
		}catch(Throwable var1_1){
			MainActivity var23 = this.this$0;
			String var24 = "❌ ОШИБКА MTAPI: ";
			StringBuilder var25 = new StringBuilder((String)(var24));
			var25.append(var1_1.getMessage());
			MainActivity.access$400(var23,var25.toString());
		}
	}
}