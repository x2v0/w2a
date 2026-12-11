package wta.shell;

import android.util.Log;
import android.webkit.ConsoleMessage;
import android.webkit.WebChromeClient;

public class MainActivity$2 extends WebChromeClient {
	// Fields
	final MainActivity this$0;

	MainActivity$2(final MainActivity var1) {
		this.this$0 = var1;
	}
	public boolean onConsoleMessage(ConsoleMessage var1) {
		StringBuilder var2 = new StringBuilder();
		var2.append(var1.message());
		var2.append(" @ ");
		var2.append(var1.sourceId());
		var2.append(":");
		var2.append(var1.lineNumber());
		Log.i("WebConsole",var2.toString());
		return (((1) & 1) != 0);
	}
}