package wta.shell;

import android.content.res.AssetManager;
import android.webkit.JavascriptInterface;
import java.io.IOException;
import java.io.InputStream;

public class MainActivity$AndroidFileBridge {
	// Fields
	final MainActivity this$0;

	public MainActivity$AndroidFileBridge(final MainActivity var1) {
		this.this$0 = var1;
	}
	@JavascriptInterface()
	public String readFile(String var1) {
try {
		String var2 = "html/";
		String var9;
		try{
			AssetManager var3 = this.this$0.getAssets();
			StringBuilder var4 = new StringBuilder((String)(var2));
			var4.append(var1);
			InputStream var5 = var3.open(var4.toString());
			int var6 = var5.available();
			byte[] var7 = new byte[var6];
			var5.read(var7);
			var5.close();
			String var8 = "UTF-8";
			var9 = new String((byte[])(var7),(String)(var8));
		}catch(IOException var4_1){
			String var10 = "{\"error\":\"";
			StringBuilder var11 = new StringBuilder((String)(var10));
			var11.append(var4_1.getMessage());
			var11.append("\"}");
			return var11.toString();
		}
		return var9;

} catch (java.lang.Throwable jdec$escape$0) {
throw jdec$rethrow$0(jdec$escape$0);
}
	}
	private static <E extends java.lang.Throwable> java.lang.RuntimeException jdec$rethrow$0(java.lang.Throwable failure) throws E {throw (E) failure;}
}