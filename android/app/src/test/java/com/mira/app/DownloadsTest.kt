package com.mira.app

import com.mira.app.core.Downloads
import org.junit.Assert.assertEquals
import org.junit.Test

class DownloadsTest {
    @Test
    fun decodesRfc5987Utf8Names() {
        val header = "attachment; filename*=UTF-8''%E5%8E%9F%E5%9B%BE%20%E6%B5%B7%E8%BE%B9.jpg"
        assertEquals("原图 海边.jpg", Downloads.filenameFromDisposition(header, "fallback.jpg"))
    }

    @Test
    fun readsPlainQuotedNames() {
        assertEquals("beach 01.jpg", Downloads.filenameFromDisposition("attachment; filename=\"beach 01.jpg\"", "x.jpg"))
        assertEquals("beach.jpg", Downloads.filenameFromDisposition("attachment; filename=beach.jpg", "x.jpg"))
    }

    @Test
    fun neverEscapesTheDownloadFolder() {
        assertEquals("passwd", Downloads.filenameFromDisposition("attachment; filename=\"../../etc/passwd\"", "x.jpg"))
        assertEquals("a.jpg", Downloads.filenameFromDisposition("attachment; filename=\"C:\\\\temp\\\\a.jpg\"", "x.jpg"))
    }

    @Test
    fun fallsBackWhenHeaderIsMissingOrUseless() {
        assertEquals("photo.jpg", Downloads.filenameFromDisposition(null, "photo.jpg"))
        assertEquals("photo.jpg", Downloads.filenameFromDisposition("attachment", "photo.jpg"))
        assertEquals("mira-photo.jpg", Downloads.sanitize(""))
        assertEquals("mira-photo.jpg", Downloads.sanitize("   "))
    }
}
