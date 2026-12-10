import 'package:flutter/foundation.dart';

/// Application-level environment configuration for the FindIt mobile client.
class AppConfig {
  AppConfig._();

  static const String _envBaseUrl = String.fromEnvironment('API_BASE_URL');

  /// Base URL of the Go REST API including the `/api/v1` prefix.
  static String get apiBaseUrl {
    if (_envBaseUrl.isNotEmpty) {
      return _envBaseUrl;
    }
    if (!kIsWeb && defaultTargetPlatform == TargetPlatform.android) {
      return 'http://10.0.2.2:8080/api/v1';
    }
    return 'http://localhost:8080/api/v1';
  }

  /// Root origin URL used to resolve static `/uploads/...` image URLs.
  static String get serverOrigin {
    final uri = Uri.parse(apiBaseUrl);
    return '${uri.scheme}://${uri.authority}';
  }

  /// Resolves a relative `/uploads/...` path or full URL into a fetchable image URL.
  static String resolveMediaUrl(String pathOrUrl) {
    if (pathOrUrl.startsWith('http://') || pathOrUrl.startsWith('https://')) {
      return pathOrUrl;
    }
    if (pathOrUrl.startsWith('/')) {
      return '$serverOrigin$pathOrUrl';
    }
    return '$serverOrigin/$pathOrUrl';
  }
}
