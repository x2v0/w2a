package wta.shell;

import android.print.PrintAttributes;
import android.print.PrintDocumentAdapter;
import android.print.PrintJob;
import android.print.PrintManager;
import android.webkit.WebView;

public class MainActivity$5$1 implements Runnable {
	// Fields
	final MainActivity$5 this$1;

	MainActivity$5$1(final MainActivity$5 var1) {
		this.this$1 = var1;
	}
	public void run() {
		MainActivity var1 = this.this$1.this$0;
		PrintManager var2 = ((PrintManager)(var1.getSystemService("print")));
		StringBuilder var3 = new StringBuilder();
		MainActivity var4 = this.this$1.this$0;
		var3.append(var4.getString(17039375));
		var3.append(" Document");
		String var5 = var3.toString();
		PrintDocumentAdapter var6 = MainActivity.access$300(this.this$1.this$0).createPrintDocumentAdapter(var5);
		var2.print(var5,var6,new PrintAttributes.Builder().build());
	}
}