// upupa_frontend/test/features/auth/pages/login_screen_test.dart
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:upupa_frontend/features/auth/pages/forgot_password_screen.dart';
import 'package:upupa_frontend/features/auth/pages/login_screen.dart';
import 'package:upupa_frontend/features/auth/widgets/login_form.dart';

void main() {
  Widget buildTestWidget({Map<String, WidgetBuilder>? routes}) {
    return MaterialApp(
      home: const LoginScreen(),
      routes:
          routes ??
          {
            '/collections': (context) =>
                const Scaffold(body: Text('Collections Route')),
            '/register': (context) =>
                const Scaffold(body: Text('Register Route')),
          },
    );
  }

  group('LoginScreen', () {
    testWidgets('renders title, LoginForm, and Forgot Password button', (
      tester,
    ) async {
      await tester.pumpWidget(buildTestWidget());

      expect(
        find.descendant(of: find.byType(AppBar), matching: find.text('Login')),
        findsOneWidget,
      );
      expect(find.byType(LoginForm), findsOneWidget);
      expect(
        find.widgetWithText(TextButton, 'Forgot Password?'),
        findsOneWidget,
      );
    });

    testWidgets('navigates to ForgotPasswordScreen when tapped', (
      tester,
    ) async {
      await tester.pumpWidget(buildTestWidget());

      await tester.tap(find.widgetWithText(TextButton, 'Forgot Password?'));
      await tester.pumpAndSettle();

      expect(find.byType(ForgotPasswordScreen), findsOneWidget);
      expect(find.text('Forgot Password'), findsOneWidget);
    });

    testWidgets('triggers submit flow and resets isLoading after completion', (
      tester,
    ) async {
      await tester.pumpWidget(buildTestWidget());

      final form = tester.widget<LoginForm>(find.byType(LoginForm));
      form.onLoginSubmit('test@example.com', 'password123');
      await tester.pumpAndSettle();

      expect(
        tester.widget<LoginForm>(find.byType(LoginForm)).isLoading,
        isFalse,
      );
    });
  });
}
