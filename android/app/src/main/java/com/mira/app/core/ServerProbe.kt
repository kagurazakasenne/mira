package com.mira.app.core

import org.json.JSONObject
import java.io.IOException
import java.net.ConnectException
import java.net.HttpURLConnection
import java.net.SocketTimeoutException
import java.net.URL
import java.net.UnknownHostException

/** Checks that a URL really is a running Mira server (GET /api/health). */
object ServerProbe {
    data class Info(val name: String, val version: String)

    sealed class Result {
        data class Ok(val info: Info) : Result()
        data class Fail(val message: String) : Result()
    }

    fun check(baseUrl: String): Result {
        var conn: HttpURLConnection? = null
        try {
            conn = (URL("$baseUrl/api/health").openConnection() as HttpURLConnection).apply {
                connectTimeout = 4000
                readTimeout = 4000
                requestMethod = "GET"
                setRequestProperty("Accept", "application/json")
                useCaches = false
            }
            val code = conn.responseCode
            if (code != 200) {
                return Result.Fail("服务器返回 HTTP $code，这个端口可能不是 Mira，请检查地址。")
            }
            val text = conn.inputStream.bufferedReader(Charsets.UTF_8).use { it.readText() }
            val json = try {
                JSONObject(text)
            } catch (_: Exception) {
                return Result.Fail("这个地址能打开，但不是 Mira 服务器。")
            }
            if (!json.optBoolean("ok", false) || !json.has("version")) {
                return Result.Fail("这个地址能打开，但不是 Mira 服务器。")
            }
            return Result.Ok(
                Info(
                    name = json.optString("name").trim().ifEmpty { "Mira" },
                    version = json.optString("version").trim(),
                ),
            )
        } catch (_: SocketTimeoutException) {
            return Result.Fail("连接超时：请确认地址和端口正确，并且手机与服务器在同一个局域网。")
        } catch (_: UnknownHostException) {
            return Result.Fail("找不到这个地址，请检查有没有输错。")
        } catch (_: ConnectException) {
            return Result.Fail("连不上服务器：请确认 Mira 正在运行，地址和端口没有写错。")
        } catch (_: IOException) {
            return Result.Fail("网络连接失败：请确认手机和服务器连的是同一个 Wi-Fi。")
        } catch (_: Exception) {
            return Result.Fail("连接失败，请检查地址后重试。")
        } finally {
            conn?.disconnect()
        }
    }
}
