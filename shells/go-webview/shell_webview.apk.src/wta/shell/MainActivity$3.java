package wta.shell;

import android.webkit.JavascriptInterface;

public class MainActivity$3 {
	// Fields
	final MainActivity this$0;

	MainActivity$3(final MainActivity var1) {
		this.this$0 = var1;
	}
	@JavascriptInterface()
	public void print() {
		MainActivity var1 = this.this$0;
		var1.runOnUiThread(new MainActivity$3$1(this));
	}
}