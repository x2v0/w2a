package wta.shell;

import android.content.ClipData;
import android.content.ClipboardManager;
import android.webkit.JavascriptInterface;

public class MainActivity$AndroidClipBridge {
	// Fields
	final MainActivity this$0;

	public MainActivity$AndroidClipBridge(final MainActivity var1) {
		this.this$0 = var1;
	}
	@JavascriptInterface()
	public String read() {
		try{
			MainActivity var1 = this.this$0;
			ClipboardManager var2 = ((ClipboardManager)(var1.getSystemService("clipboard")));
			if ((var2.hasPrimaryClip()) && ((var2.getPrimaryClip().getItemCount()) > (0))){
				ClipData var3 = var2.getPrimaryClip();
				return var3.getItemAt(0).getText().toString();
			}else{
				return "(empty)";
			}
		}catch(Exception var1_1){
			String var4 = "ERROR: ";
			StringBuilder var5 = new StringBuilder((String)(var4));
			var5.append(var1_1.getMessage());
			return var5.toString();
		}
	}
}