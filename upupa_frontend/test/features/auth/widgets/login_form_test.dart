// upupa_frontend/test/features/auth/widgets/login_form_test.dart
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:upupa_frontend/features/auth/widgets/login_form.dart';

void main() {
  Widget buildTestWidget({
    LoginSubmitCallback? onLoginSubmit,
    VoidCallback? onNavigateToRegister,
    bool isLoading = false,
  }) {
    return MaterialApp(
      home: Scaffold(
        body: LoginForm(
          onLoginSubmit: onLoginSubmit ?? (_, __) {},
          onNavigateToRegister: onNavigateToRegister ?? () {},
          isLoading: isLoading,
        ),
      ),
    );
  }

  group('LoginForm', () {
    testWidgets('validates invalid email and empty password', (tester) async {
      var submitted = false;

      await tester.pumpWidget(
        buildTestWidget(onLoginSubmit: (_, __) => submitted = true),
      );

      await tester.enterText(
        find.widgetWithText(TextFormField, 'Email'),
        'invalid-email',
      );
      await tester.tap(find.widgetWithText(ElevatedButton, 'Login'));
      await tester.pump();

      expect(find.text('Enter a valid email address'), findsOneWidget);
      expect(find.text('Password is required'), findsOneWidget);
      expect(submitted, isFalse);
    });

    testWidgets('trims email and calls onLoginSubmit when form is valid', (
      tester,
    ) async {
      String? receivedEmail;
      String? receivedPassword;

      await tester.pumpWidget(
        buildTestWidget(
          onLoginSubmit: (email, password) {
            receivedEmail = email;
            receivedPassword = password;
          },
        ),
      );

      await tester.enterText(
        find.widgetWithText(TextFormField, 'Email'),
        '  alice@example.com  ',
      );
      await tester.enterText(
        find.widgetWithText(TextFormField, 'Password'),
        'secret123',
      );
      await tester.tap(find.widgetWithText(ElevatedButton, 'Login'));
      await tester.pump();

      expect(receivedEmail, 'alice@example.com');
      expect(receivedPassword, 'secret123');
    });

    testWidgets(
      'shows loading indicator instead of Login button when isLoading',
      (tester) async {
        await tester.pumpWidget(buildTestWidget(isLoading: true));

        expect(find.byType(CircularProgressIndicator), findsOneWidget);
        expect(find.widgetWithText(ElevatedButton, 'Login'), findsNothing);
      },
    );

    testWidgets('calls onNavigateToRegister when register link is tapped', (
      tester,
    ) async {
      var navigated = false;

      await tester.pumpWidget(
        buildTestWidget(onNavigateToRegister: () => navigated = true),
      );

      await tester.tap(
        find.widgetWithText(TextButton, "Don't have an account? Register"),
      );
      await tester.pump();

      expect(navigated, isTrue);
    });
  });
}
