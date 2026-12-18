import 'dart:convert';
import 'dart:typed_data';

/// Pure-Dart HMAC-SHA256 webhook signer and verifier supporting both
/// timestamped (`t=<ts>,v1=<hex>`) and raw (`<hex>`) signatures.
class WebhookVerifier {
  const WebhookVerifier._();

  /// Signs [rawBody] using HMAC-SHA256 with [secret].
  ///
  /// When [raw] is `true`, returns the lowercase hex digest over `rawBody`.
  /// Otherwise, returns `t=<timestamp>,v1=<hex>` over `"$timestamp.$rawBody"`,
  /// defaulting [timestamp] to the current UTC Unix timestamp in seconds.
  static String signPayload(
    String rawBody,
    String secret, {
    int? timestamp,
    bool raw = false,
  }) {
    if (secret.isEmpty) {
      throw ArgumentError.value(secret, 'secret', 'Webhook secret must not be empty.');
    }
    if (raw) {
      return _hmacSha256Hex(secret, rawBody);
    }
    final ts = timestamp ?? (DateTime.now().toUtc().millisecondsSinceEpoch ~/ 1000);
    final sig = _hmacSha256Hex(secret, '$ts.$rawBody');
    return 't=$ts,v1=$sig';
  }

  /// Verifies [signatureHeader] against [rawBody] using [secret].
  ///
  /// Supports:
  /// - Timestamped format: `t=<ts>,v1=<hex>` signed over `"$ts.$rawBody"`.
  ///   When [toleranceSeconds] > 0, checks `|now - ts| <= toleranceSeconds`.
  /// - Raw hex format: `<hex>` signed over `rawBody`.
  ///
  /// Uses constant-time byte comparison to prevent timing side channels.
  static bool verifySignature(
    String rawBody,
    String signatureHeader,
    String secret, {
    int toleranceSeconds = 300,
    int? nowTimestamp,
  }) {
    final trimmedHeader = signatureHeader.trim();
    if (trimmedHeader.isEmpty || secret.isEmpty) {
      return false;
    }

    if (trimmedHeader.contains('t=') || trimmedHeader.contains('v1=')) {
      int? timestamp;
      final signatures = <String>[];

      for (final part in trimmedHeader.split(',')) {
        final segment = part.trim();
        if (segment.isEmpty) continue;
        final eqIndex = segment.indexOf('=');
        if (eqIndex <= 0) continue;
        final key = segment.substring(0, eqIndex).trim();
        final value = segment.substring(eqIndex + 1).trim();
        if (key == 't') {
          timestamp = int.tryParse(value);
        } else if (key == 'v1' && value.isNotEmpty) {
          signatures.add(value.toLowerCase());
        }
      }

      if (timestamp == null || signatures.isEmpty) {
        return false;
      }

      if (toleranceSeconds > 0) {
        final now = nowTimestamp ?? (DateTime.now().toUtc().millisecondsSinceEpoch ~/ 1000);
        if ((now - timestamp).abs() > toleranceSeconds) {
          return false;
        }
      }

      final expected = _hmacSha256Hex(secret, '$timestamp.$rawBody');
      for (final candidate in signatures) {
        if (_constantTimeEquals(expected, candidate)) {
          return true;
        }
      }
      return false;
    }

    final expectedRaw = _hmacSha256Hex(secret, rawBody);
    return _constantTimeEquals(expectedRaw, trimmedHeader.toLowerCase());
  }

  static bool _constantTimeEquals(String a, String b) {
    final bytesA = utf8.encode(a);
    final bytesB = utf8.encode(b);
    if (bytesA.length != bytesB.length) {
      return false;
    }
    var diff = 0;
    for (var i = 0; i < bytesA.length; i++) {
      diff |= bytesA[i] ^ bytesB[i];
    }
    return diff == 0;
  }

  static String _hmacSha256Hex(String secret, String message) {
    const blockSize = 64;
    var keyBytes = Uint8List.fromList(utf8.encode(secret));
    if (keyBytes.length > blockSize) {
      keyBytes = _sha256(keyBytes);
    }

    final paddedKey = Uint8List(blockSize)..setAll(0, keyBytes);
    final ipad = Uint8List(blockSize);
    final opad = Uint8List(blockSize);
    for (var i = 0; i < blockSize; i++) {
      ipad[i] = paddedKey[i] ^ 0x36;
      opad[i] = paddedKey[i] ^ 0x5c;
    }

    final msgBytes = utf8.encode(message);
    final innerInput = Uint8List(blockSize + msgBytes.length)
      ..setAll(0, ipad)
      ..setAll(blockSize, msgBytes);
    final innerHash = _sha256(innerInput);

    final outerInput = Uint8List(blockSize + innerHash.length)
      ..setAll(0, opad)
      ..setAll(blockSize, innerHash);
    final digest = _sha256(outerInput);

    final hexBuffer = StringBuffer();
    for (final byte in digest) {
      hexBuffer.write(byte.toRadixString(16).padLeft(2, '0'));
    }
    return hexBuffer.toString();
  }

  static Uint8List _sha256(List<int> data) {
    const k = <int>[
      0x428a2f98, 0x71374491, 0xb5c0fbcf, 0xe9b5dba5, 0x3956c25b, 0x59f111f1, 0x923f82a4, 0xab1c5ed5,
      0xd807aa98, 0x12835b01, 0x243185be, 0x550c7dc3, 0x72be5d74, 0x80deb1fe, 0x9bdc06a7, 0xc19bf174,
      0xe49b69c1, 0xefbe4786, 0x0fc19dc6, 0x240ca1cc, 0x2de92c6f, 0x4a7484aa, 0x5cb0a9dc, 0x76f988da,
      0x983e5152, 0xa831c66d, 0xb00327c8, 0xbf597fc7, 0xc6e00bf3, 0xd5a79147, 0x06ca6351, 0x14292967,
      0x27b70a85, 0x2e1b2138, 0x4d2c6dfc, 0x53380d13, 0x650a7354, 0x766a0abb, 0x81c2c92e, 0x92722c85,
      0xa2bfe8a1, 0xa81a664b, 0xc24b8b70, 0xc76c51a3, 0xd192e819, 0xd6990624, 0xf40e3585, 0x106aa070,
      0x19a4c116, 0x1e376c08, 0x2748774c, 0x34b0bcb5, 0x391c0cb3, 0x4ed8aa4a, 0x5b9cca4f, 0x682e6ff3,
      0x748f82ee, 0x78a5636f, 0x84c87814, 0x8cc70208, 0x90befffa, 0xa4506ceb, 0xbef9a3f7, 0xc67178f2,
    ];

    final hash = Uint32List.fromList(<int>[
      0x6a09e667,
      0xbb67ae85,
      0x3c6ef372,
      0xa54ff53a,
      0x510e527f,
      0x9b05688c,
      0x1f83d9ab,
      0x5be0cd19,
    ]);

    final bitLen = data.length * 8;
    final padZeroLen = (55 - data.length) % 64;
    final totalLen = data.length + 1 + (padZeroLen < 0 ? padZeroLen + 64 : padZeroLen) + 8;
    final padded = Uint8List(totalLen);
    padded.setAll(0, data);
    padded[data.length] = 0x80;

    final byteData = ByteData.sublistView(padded);
    byteData.setUint32(totalLen - 8, (bitLen ~/ 0x100000000) & 0xffffffff, Endian.big);
    byteData.setUint32(totalLen - 4, bitLen & 0xffffffff, Endian.big);

    final w = Uint32List(64);
    for (var offset = 0; offset < totalLen; offset += 64) {
      for (var i = 0; i < 16; i++) {
        w[i] = byteData.getUint32(offset + i * 4, Endian.big);
      }
      for (var i = 16; i < 64; i++) {
        final s0 = _rotr(w[i - 15], 7) ^ _rotr(w[i - 15], 18) ^ (w[i - 15] >> 3);
        final s1 = _rotr(w[i - 2], 17) ^ _rotr(w[i - 2], 19) ^ (w[i - 2] >> 10);
        w[i] = (w[i - 16] + s0 + w[i - 7] + s1) & 0xffffffff;
      }

      var a = hash[0];
      var b = hash[1];
      var c = hash[2];
      var d = hash[3];
      var e = hash[4];
      var f = hash[5];
      var g = hash[6];
      var h = hash[7];

      for (var i = 0; i < 64; i++) {
        final s1 = _rotr(e, 6) ^ _rotr(e, 11) ^ _rotr(e, 25);
        final ch = (e & f) ^ ((~e & 0xffffffff) & g);
        final temp1 = (h + s1 + ch + k[i] + w[i]) & 0xffffffff;
        final s0 = _rotr(a, 2) ^ _rotr(a, 13) ^ _rotr(a, 22);
        final maj = (a & b) ^ (a & c) ^ (b & c);
        final temp2 = (s0 + maj) & 0xffffffff;

        h = g;
        g = f;
        f = e;
        e = (d + temp1) & 0xffffffff;
        d = c;
        c = b;
        b = a;
        a = (temp1 + temp2) & 0xffffffff;
      }

      hash[0] = (hash[0] + a) & 0xffffffff;
      hash[1] = (hash[1] + b) & 0xffffffff;
      hash[2] = (hash[2] + c) & 0xffffffff;
      hash[3] = (hash[3] + d) & 0xffffffff;
      hash[4] = (hash[4] + e) & 0xffffffff;
      hash[5] = (hash[5] + f) & 0xffffffff;
      hash[6] = (hash[6] + g) & 0xffffffff;
      hash[7] = (hash[7] + h) & 0xffffffff;
    }

    final out = Uint8List(32);
    final outView = ByteData.sublistView(out);
    for (var i = 0; i < 8; i++) {
      outView.setUint32(i * 4, hash[i], Endian.big);
    }
    return out;
  }

  static int _rotr(int value, int bits) {
    final v = value & 0xffffffff;
    return ((v >> bits) | (v << (32 - bits))) & 0xffffffff;
  }
}
