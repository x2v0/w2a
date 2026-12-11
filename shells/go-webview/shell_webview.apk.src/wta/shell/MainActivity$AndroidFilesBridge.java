package wta.shell;

import android.webkit.JavascriptInterface;
import java.io.File;

public class MainActivity$AndroidFilesBridge {
	// Fields
	final MainActivity this$0;

	public MainActivity$AndroidFilesBridge(final MainActivity var1) {
		this.this$0 = var1;
	}
	@JavascriptInterface()
	public String list(String var1) {
		String var2 = "Listing: ";
		String var3 = "Cannot list: ";
		try{
			File[] var4 = new File((String)(var1)).listFiles();
			if ((var4) == (null)){
				StringBuilder var5 = new StringBuilder((String)(var3));
				var5.append(var1);
				return var5.toString();
			}else{
				StringBuilder var6 = new StringBuilder((String)(var2));
				var6.append(var1);
				var6.append("\n\n");
				String var7 = var6.toString();
				StringBuilder var8 = new StringBuilder((String)(var7));
				int var9 = var4.length;
				for(int var10 = 0; (var10) < (var9); var10++) {
				File var11 = var4[var10];
				String var12;
				if (var11.isDirectory()){
					var12 = "[DIR]  ";
				}else{
					var12 = "[FILE] ";
				}
				var8.append(var12);
				var8.append(var11.getName());
				if (var11.isFile()){
					var8.append(" (");
					var8.append(var11.length());
					var8.append(" b)");
				}
				var8.append("\n");
				}
				String var13 = var8.toString();
				return var13;
			}
		}catch(Exception var7_1){
			String var14 = "ERROR: ";
			StringBuilder var15 = new StringBuilder((String)(var14));
			var15.append(var7_1.getMessage());
			return var15.toString();
		}
	}
}