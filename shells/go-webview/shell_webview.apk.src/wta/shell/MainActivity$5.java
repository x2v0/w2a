package wta.shell;

import android.webkit.JavascriptInterface;

public class MainActivity$5 {
	// Fields
	final MainActivity this$0;

	MainActivity$5(final MainActivity var1) {
		this.this$0 = var1;
	}
	@JavascriptInterface()
	public void print() {
		MainActivity var1 = this.this$0;
		var1.runOnUiThread(new MainActivity$5$1(this));
	}
}