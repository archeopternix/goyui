param(
    [Parameter(Mandatory = $true)][int]$ProcessId,
    [Parameter(Mandatory = $true)][string]$OutputPath
)

$ErrorActionPreference = 'Stop'
$studio = Get-Process -Id $ProcessId
if ($studio.MainWindowHandle -eq 0 -or $studio.MainWindowTitle -ne 'GoYUI Studio') {
    throw "Process $ProcessId does not have a GoYUI Studio window."
}

if (-not ('GoYUIStudioCapture' -as [type])) {
    Add-Type -ReferencedAssemblies System.Drawing -TypeDefinition @'
using System;
using System.Drawing;
using System.Drawing.Imaging;
using System.Runtime.InteropServices;

public static class GoYUIStudioCapture {
    [StructLayout(LayoutKind.Sequential)]
    private struct Rect { public int Left, Top, Right, Bottom; }

    [DllImport("user32.dll")] private static extern bool GetClientRect(IntPtr window, out Rect rect);
    [DllImport("user32.dll")] private static extern uint GetDpiForWindow(IntPtr window);
    [DllImport("user32.dll")] private static extern bool PrintWindow(IntPtr window, IntPtr context, uint flags);
    [DllImport("user32.dll")] private static extern IntPtr SetThreadDpiAwarenessContext(IntPtr context);

    public static string Save(IntPtr window, string outputPath) {
        var oldContext = SetThreadDpiAwarenessContext(new IntPtr(-4)); // Per-monitor aware v2
        try {
            Rect rect;
            if (!GetClientRect(window, out rect) || rect.Right <= rect.Left || rect.Bottom <= rect.Top) {
                throw new InvalidOperationException("Studio client area is unavailable.");
            }
            int width = rect.Right - rect.Left;
            int height = rect.Bottom - rect.Top;
            using (var bitmap = new Bitmap(width, height))
            using (var graphics = Graphics.FromImage(bitmap)) {
                var context = graphics.GetHdc();
                try {
                    if (!PrintWindow(window, context, 3)) { // Client area and full content
                        throw new InvalidOperationException("Windows could not capture Studio.");
                    }
                } finally {
                    graphics.ReleaseHdc(context);
                }
                bitmap.Save(outputPath, ImageFormat.Png);
            }
            return String.Format("{0} x {1}, {2} DPI: {3}", width, height, GetDpiForWindow(window), outputPath);
        } finally {
            if (oldContext != IntPtr.Zero) {
                SetThreadDpiAwarenessContext(oldContext);
            }
        }
    }
}
'@
}

$path = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($OutputPath)
[GoYUIStudioCapture]::Save($studio.MainWindowHandle, $path)
