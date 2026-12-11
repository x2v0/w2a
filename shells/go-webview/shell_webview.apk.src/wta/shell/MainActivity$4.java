package wta.shell;

import android.os.Process;
import android.webkit.JavascriptInterface;
import java.io.BufferedReader;
import java.io.InputStream;
import java.io.InputStreamReader;
import java.io.Reader;

public class MainActivity$4 {
	// Fields
	final MainActivity this$0;

	MainActivity$4(final MainActivity var1) {
		this.this$0 = var1;
	}
	@JavascriptInterface()
	public String getLogcat(int var1) {
		String var2 = "--pid=";
		try{
			Runtime var3 = Runtime.getRuntime();
			String var4 = "logcat";
			String var5 = "-d";
			String var6 = "-t";
			String var7 = String.valueOf(var1);
			StringBuilder var8 = new StringBuilder((String)(var2));
			var8.append(Process.myPid());
			String var9 = var8.toString();
			String[] var10 = new String[]{var4,var5,var6,var7,var9};
			InputStream var11 = var3.exec(var10).getInputStream();
			InputStreamReader var12 = new InputStreamReader(var11);
			BufferedReader var13 = new BufferedReader((Reader)(var12));
			StringBuilder var14 = new StringBuilder();
			int var15 = 0;
			do{
				String var16 = var13.readLine();
				if (((var16) != (null)) && ((var15) < (500))){
					var14.append(var16);
					var14.append('\n');
					var15++;
					continue;
				}else{
					break;
				}
			} while (true);
			var13.close();
			String var17 = var14.toString();
			return var17;
		}catch(Exception var5_1){
			String var18 = "[logcat error] ";
			StringBuilder var19 = new StringBuilder((String)(var18));
			var19.append(var5_1.getMessage());
			return var19.toString();
		}
	}
}