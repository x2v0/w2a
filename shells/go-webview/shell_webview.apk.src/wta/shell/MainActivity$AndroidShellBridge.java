package wta.shell;

import android.webkit.JavascriptInterface;
import java.io.BufferedReader;
import java.io.InputStream;
import java.io.InputStreamReader;
import java.io.Reader;

public class MainActivity$AndroidShellBridge {
	// Fields
	final MainActivity this$0;

	public MainActivity$AndroidShellBridge(final MainActivity var1) {
		this.this$0 = var1;
	}
	@JavascriptInterface()
	public String run(String var1) {
		;
		try{
			Process var2 = Runtime.getRuntime().exec(var1);
			InputStream var3 = var2.getInputStream();
			InputStreamReader var4 = new InputStreamReader(var3);
			BufferedReader var5 = new BufferedReader((Reader)(var4));
			StringBuilder var6 = new StringBuilder();
			do{
				String var7 = var5.readLine();
				if ((var7) != (null)){
					var6.append(var7);
					var6.append("\n");
					continue;
				}else{
					break;
				}
			} while (true);
			var5.close();
			var2.waitFor();
			String var8 = var6.toString();
			String var9 = var8.trim();
			return var9;
		}catch(Exception var3_1){
			String var10 = "ERROR: ";
			StringBuilder var11 = new StringBuilder((String)(var10));
			var11.append(var3_1.getMessage());
			return var11.toString();
		}
	}
}