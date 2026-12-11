package wta.shell;

import android.os.Build;
import android.os.Process;
import android.webkit.JavascriptInterface;
import java.io.File;

public class MainActivity$AndroidSystemBridge {
	// Fields
	final MainActivity this$0;

	public MainActivity$AndroidSystemBridge(final MainActivity var1) {
		this.this$0 = var1;
	}
	@JavascriptInterface()
	public String getInfo() {
		String var1 = "MODEL: ";
		StringBuilder var2 = new StringBuilder((String)(var1));
		var2.append(Build.MODEL);
		var2.append("\nMANUFACTURER: ");
		var2.append(Build.MANUFACTURER);
		var2.append("\nSDK_INT: ");
		var2.append(Build.VERSION.SDK_INT);
		var2.append("\nRELEASE: ");
		var2.append(Build.VERSION.RELEASE);
		var2.append("\nABI: ");
		String[] var3 = Build.SUPPORTED_ABIS;
		var2.append(var3[0]);
		var2.append("\nUID: ");
		var2.append(Process.myUid());
		var2.append("\nPID: ");
		var2.append(Process.myPid());
		var2.append("\nAPP_DIR: ");
		var2.append(this.this$0.getFilesDir().getAbsolutePath());
		var2.append("\nCACHE_DIR: ");
		var2.append(this.this$0.getCacheDir().getAbsolutePath());
		var2.append("\nEXTERNAL: ");
		MainActivity var4 = this.this$0;
		var2.append((Object)(var4.getExternalFilesDir("null")));
		return var2.toString();
	}
}