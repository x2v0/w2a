package wta.shell;

import android.app.AlertDialog;
import android.content.Context;
import android.content.DialogInterface;

public class MainActivity$8 implements Runnable {
	// Fields
	final MainActivity this$0;
	final String val$msg;

	MainActivity$8(final MainActivity var1, final String var2) {
		this.this$0 = var1;
		this.val$msg = var2;
	}
	public void run() {
		MainActivity var1 = this.this$0;
		AlertDialog.Builder var2 = new AlertDialog.Builder((Context)(var1));
		AlertDialog.Builder var3 = var2.setTitle((CharSequence)("MTAPI Status"));
		AlertDialog.Builder var4 = var3.setMessage(this.val$msg);
		String var5 = "OK";
		var4.setPositiveButton(var5,null).show();
	}
}