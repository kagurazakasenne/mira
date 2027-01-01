package com.mira.app.core

import org.json.JSONObject
import java.net.DatagramPacket
import java.net.DatagramSocket
import java.net.Inet4Address
import java.net.InetAddress
import java.net.NetworkInterface
import java.net.SocketTimeoutException

/**
 * Finds Mira servers on the local network.
 *
 * The server answers a tiny UDP probe (`MIRA-DISCOVER-1`) on port 47899 with
 * `{"service":"mira","name":..,"version":..,"http_port":..}`. Docker's port
 * mapping forwards unicast but drops broadcasts, so besides the broadcast
 * address the probe also sweeps the local /24 (private ranges only).
 */
object Discovery {
    const val PORT = 47899
    const val PROBE = "MIRA-DISCOVER-1"
    private const val WINDOW_MS = 1800L

    data class Candidate(val url: String, val name: String, val version: String, val host: String)

    fun scan(): List<Candidate> {
        val found = LinkedHashMap<String, Candidate>()
        val socket = try {
            DatagramSocket()
        } catch (_: Exception) {
            return emptyList()
        }
        try {
            socket.broadcast = true
            socket.soTimeout = 200

            val targets = LinkedHashSet<InetAddress>()
            try {
                targets.add(InetAddress.getByName("255.255.255.255"))
            } catch (_: Exception) {
                // no broadcast address on this device
            }
            try {
                val ifaces = NetworkInterface.getNetworkInterfaces()
                while (ifaces != null && ifaces.hasMoreElements()) {
                    val ni = ifaces.nextElement()
                    if (!ni.isUp || ni.isLoopback) continue
                    for (ia in ni.interfaceAddresses) {
                        val addr = ia.address as? Inet4Address ?: continue
                        if (!isPrivateV4(addr)) continue
                        ia.broadcast?.let { targets.add(it) }
                        targets.addAll(sweepTargets(addr, ia.networkPrefixLength.toInt()))
                    }
                }
            } catch (_: Exception) {
                // interface enumeration is best-effort
            }

            val payload = "$PROBE\n".toByteArray(Charsets.UTF_8)
            for (t in targets) {
                try {
                    socket.send(DatagramPacket(payload, payload.size, t, PORT))
                } catch (_: Exception) {
                    // host unreachable / no route: keep probing the rest
                }
            }

            val deadline = System.currentTimeMillis() + WINDOW_MS
            val buf = ByteArray(1024)
            while (System.currentTimeMillis() < deadline) {
                val packet = DatagramPacket(buf, buf.size)
                try {
                    socket.receive(packet)
                    val host = packet.address.hostAddress ?: continue
                    val text = String(packet.data, 0, packet.length, Charsets.UTF_8)
                    val c = parseAnnounce(host, text) ?: continue
                    found.putIfAbsent(c.url, c)
                } catch (_: SocketTimeoutException) {
                    // keep listening until the window closes
                } catch (_: Exception) {
                    // ignore malformed packets
                }
            }
        } catch (_: Exception) {
            // fall through with whatever was found
        } finally {
            socket.close()
        }
        return found.values.sortedWith(compareBy({ it.name.lowercase() }, { it.url }))
    }

    fun parseAnnounce(host: String, json: String): Candidate? {
        return try {
            val o = JSONObject(json)
            if (o.optString("service") != "mira") return null
            val port = o.optString("http_port").toIntOrNull()?.takeIf { it in 1..65535 } ?: ServerUrl.DEFAULT_PORT
            val name = o.optString("name").trim().ifEmpty { "Mira" }
            val version = o.optString("version").trim()
            val hostPart = if (host.contains(':')) "[$host]" else host
            Candidate(url = "http://$hostPart:$port", name = name, version = version, host = host)
        } catch (_: Exception) {
            null
        }
    }

    /** RFC 1918 / link-local / CGNAT ranges that a home LAN can use. */
    fun isPrivateV4(addr: Inet4Address): Boolean {
        val b = addr.address
        val a = b[0].toInt() and 0xff
        val c = b[1].toInt() and 0xff
        return a == 10 ||
            (a == 172 && c in 16..31) ||
            (a == 192 && c == 168) ||
            (a == 169 && c == 254) ||
            (a == 100 && c in 64..127)
    }

    /**
     * Every host address around [addr] that is worth probing: the whole subnet
     * when it is /24 or smaller, otherwise just the /24 that contains [addr].
     * The device itself is skipped.
     */
    fun sweepTargets(addr: Inet4Address, prefix: Int): List<InetAddress> {
        if (prefix !in 8..30) return emptyList()
        val ip = ipToLong(addr.address)
        val first: Long
        val last: Long
        if (prefix >= 24) {
            val mask = (-1L shl (32 - prefix)) and 0xffffffffL
            val network = ip and mask
            val broadcast = network or (mask.inv() and 0xffffffffL)
            first = network + 1
            last = broadcast - 1
        } else {
            val network = ip and 0xffffff00L
            first = network + 1
            last = network + 255
        }
        if (last < first) return emptyList()
        val out = ArrayList<InetAddress>((last - first + 1).toInt())
        var v = first
        while (v <= last) {
            if (v != ip) out.add(longToInet(v))
            v++
        }
        return out
    }

    private fun ipToLong(b: ByteArray): Long =
        ((b[0].toLong() and 0xff) shl 24) or
            ((b[1].toLong() and 0xff) shl 16) or
            ((b[2].toLong() and 0xff) shl 8) or
            (b[3].toLong() and 0xff)

    private fun longToInet(v: Long): InetAddress = InetAddress.getByAddress(
        byteArrayOf(
            ((v shr 24) and 0xff).toByte(),
            ((v shr 16) and 0xff).toByte(),
            ((v shr 8) and 0xff).toByte(),
            (v and 0xff).toByte(),
        ),
    )
}
