package com.mira.app

import com.mira.app.core.Discovery
import java.net.Inet4Address
import java.net.InetAddress
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class DiscoveryTest {
    private fun v4(s: String) = InetAddress.getByName(s) as Inet4Address

    @Test
    fun privateRanges() {
        assertTrue(Discovery.isPrivateV4(v4("192.168.1.5")))
        assertTrue(Discovery.isPrivateV4(v4("10.0.0.1")))
        assertTrue(Discovery.isPrivateV4(v4("172.16.0.1")))
        assertTrue(Discovery.isPrivateV4(v4("172.31.255.254")))
        assertTrue(Discovery.isPrivateV4(v4("169.254.1.1")))
        assertTrue(Discovery.isPrivateV4(v4("100.64.1.1")))
        assertFalse(Discovery.isPrivateV4(v4("172.32.0.1")))
        assertFalse(Discovery.isPrivateV4(v4("8.8.8.8")))
        assertFalse(Discovery.isPrivateV4(v4("192.169.1.1")))
        assertFalse(Discovery.isPrivateV4(v4("127.0.0.1")))
    }

    @Test
    fun sweepsTheWhole24() {
        val targets = Discovery.sweepTargets(v4("192.168.1.37"), 24).map { it.hostAddress }
        assertEquals(253, targets.size)
        assertTrue("192.168.1.1" in targets)
        assertTrue("192.168.1.254" in targets)
        assertFalse("192.168.1.37" in targets)
        assertFalse("192.168.1.0" in targets)
        assertFalse("192.168.1.255" in targets)
    }

    @Test
    fun sweepsSmallerSubnetsOnly() {
        val targets = Discovery.sweepTargets(v4("192.168.1.37"), 25).map { it.hostAddress }
        assertEquals(125, targets.size)
        assertTrue("192.168.1.1" in targets)
        assertTrue("192.168.1.126" in targets)
        assertFalse("192.168.1.128" in targets)
        assertFalse("192.168.1.37" in targets)
    }

    @Test
    fun bigSubnetsOnlyProbeTheOwn24() {
        val targets = Discovery.sweepTargets(v4("10.0.5.37"), 16).map { it.hostAddress }
        assertEquals(254, targets.size)
        assertTrue("10.0.5.1" in targets)
        assertTrue("10.0.5.254" in targets)
        assertFalse("10.0.5.37" in targets)
        assertFalse("10.0.6.1" in targets)
    }

    @Test
    fun ignoresPointToPointPrefixes() {
        assertTrue(Discovery.sweepTargets(v4("192.168.1.37"), 31).isEmpty())
        assertTrue(Discovery.sweepTargets(v4("192.168.1.37"), 32).isEmpty())
        assertTrue(Discovery.sweepTargets(v4("192.168.1.37"), 0).isEmpty())
    }
}
