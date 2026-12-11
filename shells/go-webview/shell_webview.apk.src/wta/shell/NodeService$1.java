package wta.shell;

import android.util.Log;

public class NodeService$1 implements com.webtoapp.core.nodejs.NodeBridge$OutputCallback {
	// Fields
	final NodeService this$0;

	NodeService$1(final NodeService var1) {
		this.this$0 = var1;
	}
	public void onOutput(String var1, boolean var2) {
		StringBuilder var3 = new StringBuilder();
		String var4;
		if (var2){
			var4 = "ERR ";
		}else{
			var4 = "";
		}
		var3.append(var4);
		var3.append(var1);
		Log.e("NodeJS",var3.toString());
	}
}