// upupa_frontend/test/features/auth/services/auth_service_test.dart
import 'package:flutter_test/flutter_test.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:upupa_frontend/features/auth/services/auth_service.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  late AuthService authService;

  setUp(() async {
    authService = AuthService();
    SharedPreferences.setMockInitialValues({});
    await authService.logout();
  });

  group('AuthService', () {
    test('returns singleton instance', () {
      final secondInstance = AuthService();
      expect(identical(authService, secondInstance), isTrue);
    });

    test('starts unauthenticated with null token and currentUser', () {
      expect(authService.isAuthenticated, isFalse);
      expect(authService.token, isNull);
      expect(authService.currentUser, isNull);
    });

    test('init keeps unauthenticated state when no token is saved', () async {
      var notified = 0;
      authService.addListener(() => notified++);

      await authService.init();

      expect(authService.isAuthenticated, isFalse);
      expect(authService.token, isNull);
      expect(authService.currentUser, isNull);
      expect(notified, 1);
    });

    test(
      'init restores session when auth_token exists in SharedPreferences',
      () async {
        SharedPreferences.setMockInitialValues({
          'auth_token': 'saved_jwt_token',
        });
        var notified = 0;
        authService.addListener(() => notified++);

        await authService.init();

        expect(authService.isAuthenticated, isTrue);
        expect(authService.token, 'saved_jwt_token');
        expect(authService.currentUser, isNotNull);
        expect(authService.currentUser?.id, 'unknown_local_id');
        expect(authService.currentUser?.email, 'local_user@upupa.local');
        expect(authService.currentUser?.isAdmin, isTrue);
        expect(notified, 1);
      },
    );

    test('logout clears token, currentUser, and SharedPreferences', () async {
      SharedPreferences.setMockInitialValues({'auth_token': 'temp_token'});
      await authService.init();
      expect(authService.isAuthenticated, isTrue);

      var notified = 0;
      authService.addListener(() => notified++);

      await authService.logout();

      expect(authService.isAuthenticated, isFalse);
      expect(authService.token, isNull);
      expect(authService.currentUser, isNull);
      expect(notified, 1);

      final prefs = await SharedPreferences.getInstance();
      expect(prefs.getString('auth_token'), isNull);
    });
  });
}
