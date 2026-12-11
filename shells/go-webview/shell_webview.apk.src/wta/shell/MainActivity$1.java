package wta.shell;

import android.webkit.ValueCallback;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import org.json.JSONObject;

public class MainActivity$1 extends WebViewClient {
	// Fields
	final MainActivity this$0;

	MainActivity$1(final MainActivity var1) {
		this.this$0 = var1;
	}
	public void onPageFinished(WebView var1, String var2) {
		String var3 = "(function(){var st=document.createElement('style');st.textContent=";
		JSONObject var4 = MainActivity.access$100(this.this$0);
		String var5 = "injectCss";
		String var6 = "";
		String var7 = var4.optString(var5,var6);
		JSONObject var8 = MainActivity.access$100(this.this$0);
		String var9 = var8.optString("injectJs",var6);
		boolean var10 = var7.isEmpty();
		ValueCallback var11 = null;
		if (!(var10)){
			try{
				String var12 = JSONObject.quote(var7);
				StringBuilder var13 = new StringBuilder((String)(var3));
				var13.append(var12);
				var13.append(";(document.head||document.documentElement).appendChild(st);})();");
				var1.evaluateJavascript(var13.toString(),var11);
			}catch(Exception ex1){

			}
		}
		if (!(var9.isEmpty())){
			var1.evaluateJavascript(var9,var11);
		}
		MainActivity.access$200(this.this$0);
	}
	public boolean shouldOverrideUrlLoading(WebView var1, String var2) {
		return MainActivity.access$000(this.this$0,var2);
	}
}