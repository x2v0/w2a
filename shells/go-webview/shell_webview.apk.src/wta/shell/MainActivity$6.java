package wta.shell;

import android.content.Context;
import android.widget.Toast;

public class MainActivity$6 implements Runnable {
	// Fields
	final MainActivity this$0;
	final String val$msg;

	MainActivity$6(final MainActivity var1, final String var2) {
		this.this$0 = var1;
		this.val$msg = var2;
	}
	public void run() {
		MainActivity var1 = this.this$0;
		String var2 = this.val$msg;
		Toast.makeText((Context)(var1),(CharSequence)(var2),1).show();
	}
}