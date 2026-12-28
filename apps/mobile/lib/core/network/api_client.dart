import 'dart:convert';
import 'dart:io';

import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../app/config/app_config.dart';
import 'api_exception.dart';

final apiClientProvider = Provider<ApiClient>((ref) {
  return ApiClient(baseUrl: AppConfig.apiBaseUrl);
});

/// Typed HTTP client foundation communicating exclusively with the Go Core API.
class ApiClient {
  ApiClient({required String baseUrl, HttpClient? httpClient})
    : _baseUri = Uri.parse(baseUrl),
      _httpClient = httpClient ?? HttpClient() {
    _httpClient.connectionTimeout = const Duration(seconds: 10);
  }

  final Uri _baseUri;
  final HttpClient _httpClient;

  Uri resolve(String path) => _baseUri.resolve(path);

  Future<Map<String, dynamic>> getJson(
    String path, {
    String? accessToken,
  }) async {
    return _sendJson('GET', path, accessToken: accessToken);
  }

  Future<Map<String, dynamic>> postJson(
    String path, {
    Map<String, dynamic>? body,
    String? accessToken,
  }) async {
    return _sendJson('POST', path, body: body, accessToken: accessToken);
  }

  Future<Map<String, dynamic>> _sendJson(
    String method,
    String path, {
    Map<String, dynamic>? body,
    String? accessToken,
  }) async {
    try {
      final request = await _httpClient.openUrl(method, resolve(path));
      request.headers.set(HttpHeaders.acceptHeader, 'application/json');
      request.headers.set(
        HttpHeaders.contentTypeHeader,
        'application/json; charset=utf-8',
      );
      if (accessToken != null && accessToken.isNotEmpty) {
        request.headers.set(
          HttpHeaders.authorizationHeader,
          'Bearer $accessToken',
        );
      }
      if (body != null) {
        request.write(jsonEncode(body));
      }

      final response = await request.close();
      final raw = await response.transform(utf8.decoder).join();
      final decoded = _tryDecodeMap(raw);

      if (response.statusCode >= 200 && response.statusCode < 300) {
        return decoded ?? <String, dynamic>{};
      }

      final serverError = decoded?['error'];
      throw ApiException(
        statusCode: response.statusCode,
        message: serverError is String && serverError.isNotEmpty
            ? serverError
            : 'Request failed with status ${response.statusCode}',
      );
    } on ApiException {
      rethrow;
    } on SocketException {
      throw const ApiException(message: 'Unable to reach MONETRA API server');
    } on FormatException {
      throw const ApiException(
        message: 'Invalid response received from server',
      );
    }
  }

  Map<String, dynamic>? _tryDecodeMap(String raw) {
    if (raw.trim().isEmpty) return null;
    final decoded = jsonDecode(raw);
    return decoded is Map<String, dynamic> ? decoded : null;
  }

  void close() {
    _httpClient.close(force: true);
  }
}
