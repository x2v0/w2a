package com.webtoapp.core.nodejs;

import android.util.Log;

public final class NodeBridge {
	// Fields
	private static final String TAG = "NodeBridge";

	static  {
		String var0 = "NodeBridge";
		try{
			System.loadLibrary("node_bridge");
			String var1 = "libnode_bridge.so loaded";
			Log.i(var0,var1);
		}catch(UnsatisfiedLinkError var1_1){
			String var2 = "libnode_bridge.so load failed: ";
			StringBuilder var3 = new StringBuilder((String)(var2));
			var3.append(var1_1.getMessage());
			Log.e(var0,var3.toString());
		}
	}
	private NodeBridge() {
	}
	public static native boolean nativeIsLoaded();
	public static native boolean nativeIsStarted();
	public static native boolean nativeLoadNode(String var0);
	public static native int nativeStartNode(String[] var0, Object var1);
}