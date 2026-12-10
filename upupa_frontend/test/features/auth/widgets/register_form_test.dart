// upupa_frontend/test/features/auth/widgets/register_form_test.dart
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:upupa_frontend/features/auth/widgets/register_form.dart';

void main() {
  Widget buildTestWidget({
    RegisterSubmitCallback? onRegisterSubmit,
    VoidCallback? onNavigateToLogin,
    bool isLoading = false,
  }) {
    return MaterialApp(
      home: Scaffold(
        body: RegisterForm(
          onRegisterSubmit: onRegisterSubmit ?? (_, __) {},
          onNavigateToLogin: onNavigateToLogin ?? () {},
          isLoading: isLoading,
        ),
      ),
    );
  }

  group('RegisterForm', () {
    testWidgets('validates email, short password, and password mismatch', (
      tester,
    ) async {
      var submitted = false;

      await tester.pumpWidget(
        buildTestWidget(onRegisterSubmit: (_, __) => submitted = true),
      );

      await tester.enterText(
        find.widgetWithText(TextFormField, 'Email'),
        'bad-email',
      );
      await tester.enterText(
        find.widgetWithText(TextFormField, 'Password'),
        '12345',
      );
      await tester.enterText(
        find.widgetWithText(TextFormField, 'Confirm Password'),
        'different',
      );
      await tester.tap(find.widgetWithText(ElevatedButton, 'Register'));
      await tester.pump();

      expect(find.text('Enter a valid email address'), findsOneWidget);
      expect(
        find.text('Password must be at least 6 characters'),
        findsOneWidget,
      );
      expect(find.text('Passwords do not match'), findsOneWidget);
      expect(submitted, isFalse);
    });

    testWidgets('calls onRegisterSubmit with trimmed email when valid', (
      tester,
    ) async {
      String? receivedEmail;
      String? receivedPassword;

      await tester.pumpWidget(
        buildTestWidget(
          onRegisterSubmit: (email, password) {
            receivedEmail = email;
            receivedPassword = password;
          },
        ),
      );

      await tester.enterText(
        find.widgetWithText(TextFormField, 'Email'),
        '  new@example.com  ',
      );
      await tester.enterText(
        find.widgetWithText(TextFormField, 'Password'),
        'pass1234',
      );
      await tester.enterText(
        find.widgetWithText(TextFormField, 'Confirm Password'),
        'pass1234',
      );
      await tester.tap(find.widgetWithText(ElevatedButton, 'Register'));
      await tester.pump();

      expect(receivedEmail, 'new@example.com');
      expect(receivedPassword, 'pass1234');
    });

    testWidgets('shows loading indicator when isLoading is true', (
      tester,
    ) async {
      await tester.pumpWidget(buildTestWidget(isLoading: true));

      expect(find.byType(CircularProgressIndicator), findsOneWidget);
      expect(find.widgetWithText(ElevatedButton, 'Register'), findsNothing);
    });

    testWidgets('calls onNavigateToLogin when login link is tapped', (
      tester,
    ) async {
      var navigated = false;

      await tester.pumpWidget(
        buildTestWidget(onNavigateToLogin: () => navigated = true),
      );

      await tester.tap(
        find.widgetWithText(TextButton, 'Already have an account? Login'),
      );
      await tester.pump();

      expect(navigated, isTrue);
    });
  });
}
