import 'dart:convert';

import 'package:http/http.dart' as http;

import '../config/app_config.dart';
import '../storage/token_storage.dart';

/// Typed HTTP exception raised by [ApiClient] when a request fails.
class ApiException implements Exception {
  ApiException({
    required this.message,
    this.statusCode,
    this.details,
  });

  final String message;
  final int? statusCode;
  final String? details;

  @override
  String toString() => details != null ? '$message ($details)' : message;
}

/// Centralized HTTP client with automatic Bearer token injection and error normalization.
class ApiClient {
  ApiClient({
    required this.tokenStorage,
    http.Client? httpClient,
    String? baseUrl,
  })  : _httpClient = httpClient ?? http.Client(),
        _baseUrl = baseUrl ?? AppConfig.apiBaseUrl;

  final TokenStorage tokenStorage;
  final http.Client _httpClient;
  final String _baseUrl;

  Uri _buildUri(String path, [Map<String, String>? queryParams]) {
    final cleanPath = path.startsWith('/') ? path : '/$path';
    final uri = Uri.parse('$_baseUrl$cleanPath');
    if (queryParams == null || queryParams.isEmpty) {
      return uri;
    }
    return uri.replace(queryParameters: queryParams);
  }

  Future<Map<String, String>> _headers({bool jsonBody = true}) async {
    final headers = <String, String>{
      'Accept': 'application/json',
    };
    if (jsonBody) {
      headers['Content-Type'] = 'application/json';
    }
    final token = await tokenStorage.readToken();
    if (token != null && token.isNotEmpty) {
      headers['Authorization'] = 'Bearer $token';
    }
    return headers;
  }

  Future<dynamic> get(
    String path, {
    Map<String, String>? queryParams,
  }) async {
    final response = await _httpClient.get(
      _buildUri(path, queryParams),
      headers: await _headers(jsonBody: false),
    );
    return _decodeResponse(response);
  }

  Future<dynamic> post(
    String path, {
    Object? body,
  }) async {
    final response = await _httpClient.post(
      _buildUri(path),
      headers: await _headers(),
      body: body != null ? jsonEncode(body) : null,
    );
    return _decodeResponse(response);
  }

  Future<dynamic> patch(
    String path, {
    Object? body,
  }) async {
    final response = await _httpClient.patch(
      _buildUri(path),
      headers: await _headers(),
      body: body != null ? jsonEncode(body) : null,
    );
    return _decodeResponse(response);
  }

  Future<dynamic> delete(String path) async {
    final response = await _httpClient.delete(
      _buildUri(path),
      headers: await _headers(jsonBody: false),
    );
    return _decodeResponse(response);
  }

  /// Uploads one or more image files to `/uploads` using multipart/form-data.
  Future<List<String>> uploadImages(List<String> filePaths) async {
    final request = http.MultipartRequest('POST', _buildUri('/uploads'));
    final headers = await _headers(jsonBody: false);
    request.headers.addAll(headers);

    for (final filePath in filePaths) {
      request.files.add(await http.MultipartFile.fromPath('images', filePath));
    }

    final streamed = await _httpClient.send(request);
    final response = await http.Response.fromStream(streamed);
    final decoded = _decodeResponse(response) as Map<String, dynamic>;
    final rawUrls = decoded['urls'] as List<dynamic>? ?? const [];
    return rawUrls.map((e) => e.toString()).toList();
  }

  dynamic _decodeResponse(http.Response response) {
    final text = response.body;
    dynamic decoded;
    if (text.isNotEmpty) {
      try {
        decoded = jsonDecode(text);
      } catch (_) {
        decoded = text;
      }
    }

    if (response.statusCode >= 200 && response.statusCode < 300) {
      return decoded;
    }

    if (decoded is Map<String, dynamic>) {
      throw ApiException(
        message: decoded['error']?.toString() ?? 'Request failed',
        statusCode: response.statusCode,
        details: decoded['details']?.toString(),
      );
    }

    throw ApiException(
      message: 'Request failed with status ${response.statusCode}',
      statusCode: response.statusCode,
    );
  }
}
