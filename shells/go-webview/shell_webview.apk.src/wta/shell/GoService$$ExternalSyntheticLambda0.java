package wta.shell;

public final class GoService$$ExternalSyntheticLambda0 implements Runnable {
	// Fields
	public final GoService f$0;
	public final String f$1;
	public final String f$2;
	public final int f$3;

	public GoService$$ExternalSyntheticLambda0(GoService var1, String var2, String var3, int var4) {
		this.f$0 = var1;
		this.f$1 = var2;
		this.f$2 = var3;
		this.f$3 = var4;
	}
	public final void run() {
		GoService var1 = this.f$0;
		String var2 = this.f$1;
		String var3 = this.f$2;
		var1.lambda$onStartCommand$0$wta_shell_GoService(var2,var3,this.f$3);
	}
}