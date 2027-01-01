package com.mira.app

import com.mira.app.core.ServerUrl
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class ServerUrlTest {
    @Test
    fun addsSchemeAndDefaultPort() {
        assertEquals("http://192.168.1.10:8686", ServerUrl.normalize("192.168.1.10"))
        assertEquals("http://192.168.1.10:8686", ServerUrl.normalize(" 192.168.1.10:8686 "))
        assertEquals("http://192.168.1.10:8686", ServerUrl.normalize("http://192.168.1.10:8686/"))
        assertEquals("http://nas.local:8686", ServerUrl.normalize("NAS.local"))
    }

    @Test
    fun keepsExplicitPortsAndHttps() {
        assertEquals("http://192.168.1.10:8080", ServerUrl.normalize("HTTP://192.168.1.10:8080/albums?x=1"))
        assertEquals("https://mira.local:443", ServerUrl.normalize("https://mira.local"))
        assertEquals("https://mira.local:8443", ServerUrl.normalize("https://mira.local:8443/path"))
    }

    @Test
    fun rejectsGarbage() {
        assertNull(ServerUrl.normalize(""))
        assertNull(ServerUrl.normalize("   "))
        assertNull(ServerUrl.normalize("ftp://192.168.1.10"))
        assertNull(ServerUrl.normalize("http://"))
        assertNull(ServerUrl.normalize("192.168.1.10 8686"))
        assertNull(ServerUrl.normalize("http://host name:8686"))
    }

    @Test
    fun displayStripsSchemeAndSlash() {
        assertEquals("192.168.1.10:8686", ServerUrl.display("http://192.168.1.10:8686/"))
        assertEquals("mira.local:443", ServerUrl.display("https://mira.local:443"))
    }

    @Test
    fun sameOriginOnlyMatchesTheServer() {
        val server = "http://192.168.1.10:8686"
        assertTrue(ServerUrl.sameOrigin("$server/", server))
        assertTrue(ServerUrl.sameOrigin("$server/albums/abc?x=1", server))
        assertTrue(ServerUrl.sameOrigin(server, server))
        assertFalse(ServerUrl.sameOrigin("http://192.168.1.10:8687/", server))
        assertFalse(ServerUrl.sameOrigin("http://192.168.1.11:8686/", server))
        assertFalse(ServerUrl.sameOrigin("https://example.com/", server))
    }
}
