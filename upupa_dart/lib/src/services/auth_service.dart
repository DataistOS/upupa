// upupa_dart/lib/src/services/auth_service.dart
import 'base_service.dart';
import '../client.dart';

class AuthService extends BaseService {
  AuthService(UpupaClient client) : super(client);

  Future<Map<String, dynamic>> login(String email, String password) async {
    final response = await client.sendPost(
      '/api/v1/login',
      body: {'email': email, 'password': password},
    );

    final data = handleResponse(response) as Map<String, dynamic>;
    _saveAuthIfPresent(data);
    return data;
  }

  Future<Map<String, dynamic>> register(Map<String, dynamic> userData) async {
    final response = await client.sendPost('/api/v1/register', body: userData);

    return handleResponse(response) as Map<String, dynamic>;
  }

  Future<Map<String, dynamic>> requestPasswordReset(String email) async {
    final response = await client.sendPost(
      '/api/v1/auth/password-reset',
      body: {'email': email},
    );

    return handleResponse(response) as Map<String, dynamic>;
  }

  Future<Map<String, dynamic>> confirmPasswordReset({
    required String token,
    required String newPassword,
  }) async {
    final response = await client.sendPost(
      '/api/v1/auth/password-reset-confirm',
      body: {'token': token, 'password': newPassword},
    );

    return handleResponse(response) as Map<String, dynamic>;
  }

  Future<Map<String, dynamic>> refreshToken() async {
    final currentRefreshToken = client.authStore.refreshToken;
    if (currentRefreshToken == null || currentRefreshToken.isEmpty) {
      throw Exception('No refresh token available');
    }

    final response = await client.sendPost(
      '/api/v1/auth/refresh',
      body: {'refresh_token': currentRefreshToken},
    );

    final data = handleResponse(response) as Map<String, dynamic>;
    _saveAuthIfPresent(data, fallbackRefreshToken: currentRefreshToken);
    return data;
  }

  Future<String> getOAuthUrl(String provider) async {
    final uri = Uri.parse(
      '/api/v1/auth/oauth2/url',
    ).replace(queryParameters: {'provider': provider});

    final response = await client.sendGet(uri.toString());
    final data = handleResponse(response) as Map<String, dynamic>;
    return data['url'] as String;
  }

  Future<Map<String, dynamic>> authWithOAuth2(
    String provider,
    String code,
  ) async {
    final response = await client.sendPost(
      '/api/v1/auth/oauth2/login',
      body: {'provider': provider, 'code': code},
    );

    final data = handleResponse(response) as Map<String, dynamic>;
    _saveAuthIfPresent(data);
    return data;
  }

  Future<dynamic> requestOtp(String email) async {
    final response = await client.sendPost(
      '/api/v1/auth/otp-request',
      body: {'email': email},
    );

    return handleResponse(response);
  }

  Future<Map<String, dynamic>> authWithOtp(String email, String code) async {
    final response = await client.sendPost(
      '/api/v1/auth/otp-login',
      body: {'email': email, 'code': code},
    );

    final data = handleResponse(response) as Map<String, dynamic>;
    _saveAuthIfPresent(data);
    return data;
  }

  Future<Map<String, dynamic>> setupMfa() async {
    final response = await client.sendPost('/api/v1/auth/mfa/setup');

    return handleResponse(response) as Map<String, dynamic>;
  }

  Future<Map<String, dynamic>> verifyMfa(String email, String code) async {
    final response = await client.sendPost(
      '/api/v1/auth/mfa/verify',
      body: {'email': email, 'code': code},
    );

    return handleResponse(response) as Map<String, dynamic>;
  }

  Future<Map<String, dynamic>> impersonate(String userId) async {
    final response = await client.sendPost(
      '/api/v1/admins/impersonate',
      body: {'user_id': userId},
    );

    final data = handleResponse(response) as Map<String, dynamic>;
    _saveAuthIfPresent(data);
    return data;
  }

  void _saveAuthIfPresent(
    Map<String, dynamic> data, {
    String? fallbackRefreshToken,
  }) {
    if (data.containsKey('token')) {
      final token = data['token'] as String;
      final refreshToken =
          data['refresh_token'] as String? ?? fallbackRefreshToken;
      final record = data['record'] as Map<String, dynamic>?;
      client.authStore.save(token, refreshToken, record);
    }
  }

  void logout() {
    client.authStore.clear();
  }

  bool get isAuthenticated => client.authStore.isValid;
}
