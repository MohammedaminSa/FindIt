import '../../../core/network/api_client.dart';
import '../../../core/storage/token_storage.dart';
import '../domain/user_model.dart';

class AuthRepository {
  AuthRepository({
    required ApiClient apiClient,
    required TokenStorage tokenStorage,
  })  : _apiClient = apiClient,
        _tokenStorage = tokenStorage;

  final ApiClient _apiClient;
  final TokenStorage _tokenStorage;

  Future<AuthResponse> login({
    required String email,
    required String password,
  }) async {
    final json = await _apiClient.post(
      '/auth/login',
      body: {'email': email.trim(), 'password': password},
    ) as Map<String, dynamic>;
    final auth = AuthResponse.fromJson(json);
    await _tokenStorage.saveToken(auth.token);
    return auth;
  }

  Future<AuthResponse> register({
    required String name,
    required String email,
    required String password,
    String? phone,
  }) async {
    final payload = <String, dynamic>{
      'name': name.trim(),
      'email': email.trim(),
      'password': password,
    };
    if (phone != null && phone.trim().isNotEmpty) {
      payload['phone'] = phone.trim();
    }

    final json = await _apiClient.post('/auth/register', body: payload)
        as Map<String, dynamic>;
    final auth = AuthResponse.fromJson(json);
    await _tokenStorage.saveToken(auth.token);
    return auth;
  }

  Future<UserModel?> restoreSession() async {
    final token = await _tokenStorage.readToken();
    if (token == null || token.isEmpty) {
      return null;
    }
    try {
      final json = await _apiClient.get('/auth/me') as Map<String, dynamic>;
      return UserModel.fromJson(json);
    } catch (_) {
      await _tokenStorage.clearToken();
      return null;
    }
  }

  Future<void> logout() async {
    await _tokenStorage.clearToken();
  }
}
