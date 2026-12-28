import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:monetra/core/network/api_client.dart';
import 'package:monetra/core/network/api_exception.dart';

void main() {
  test('ApiClient resolves paths and maps server errors safely', () async {
    final server = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
    addTearDown(() => server.close(force: true));

    server.listen((request) async {
      if (request.uri.path == '/health') {
        request.response
          ..statusCode = 200
          ..headers.contentType = ContentType.json
          ..write(jsonEncode({'status': 'ok'}));
      } else {
        request.response
          ..statusCode = 401
          ..headers.contentType = ContentType.json
          ..write(jsonEncode({'error': 'invalid email or password'}));
      }
      await request.response.close();
    });

    final client = ApiClient(baseUrl: 'http://127.0.0.1:${server.port}');
    addTearDown(client.close);

    final health = await client.getJson('/health');
    expect(health['status'], 'ok');

    await expectLater(
      () => client.postJson('/api/v1/auth/login', body: {'email': 'a@b.com'}),
      throwsA(
        isA<ApiException>()
            .having((e) => e.statusCode, 'statusCode', 401)
            .having((e) => e.message, 'message', 'invalid email or password'),
      ),
    );
  });
}
