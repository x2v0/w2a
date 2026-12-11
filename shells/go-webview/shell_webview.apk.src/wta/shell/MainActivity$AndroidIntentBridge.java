package wta.shell;

import android.content.Intent;
import android.net.Uri;
import android.webkit.JavascriptInterface;

public class MainActivity$AndroidIntentBridge {
	// Fields
	final MainActivity this$0;

	public MainActivity$AndroidIntentBridge(final MainActivity var1) {
		this.this$0 = var1;
	}
	@JavascriptInterface()
	public String openUrl(String var1) {
		String var2 = "OK: intent sent to ";
		try{
			String var3 = "android.intent.action.VIEW";
			Uri var4 = Uri.parse(var1);
			Intent var5 = new Intent(var3,var4);
			var5.addFlags(268435456);
			this.this$0.startActivity(var5);
			StringBuilder var6 = new StringBuilder((String)(var2));
			var6.append(var1);
			String var7 = var6.toString();
			return var7;
		}catch(Exception var4_1){
			String var8 = "ERROR: ";
			StringBuilder var9 = new StringBuilder((String)(var8));
			var9.append(var4_1.getMessage());
			return var9.toString();
		}
	}
}