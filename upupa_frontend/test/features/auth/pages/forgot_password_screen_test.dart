// upupa_frontend/test/features/auth/pages/forgot_password_screen_test.dart
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:upupa_frontend/features/auth/pages/forgot_password_screen.dart';

void main() {
  Widget buildTestWidget() {
    return const MaterialApp(home: ForgotPasswordScreen());
  }

  group('ForgotPasswordScreen', () {
    testWidgets('renders title, instructions, email input, and submit button', (
      tester,
    ) async {
      await tester.pumpWidget(buildTestWidget());

      expect(find.text('Forgot Password'), findsOneWidget);
      expect(
        find.text(
          'Enter your email address and we will generate a password reset link in the server console.',
        ),
        findsOneWidget,
      );
      expect(find.byType(TextField), findsOneWidget);
      expect(find.text('Email'), findsOneWidget);
      expect(
        find.widgetWithText(ElevatedButton, 'Send Reset Link'),
        findsOneWidget,
      );
    });

    testWidgets('enters email and submits form without loading stuck', (
      tester,
    ) async {
      await tester.pumpWidget(buildTestWidget());

      await tester.enterText(find.byType(TextField), '  alice@example.com  ');
      await tester.tap(find.widgetWithText(ElevatedButton, 'Send Reset Link'));
      await tester.pumpAndSettle();

      expect(find.byType(CircularProgressIndicator), findsNothing);
      expect(
        find.widgetWithText(ElevatedButton, 'Send Reset Link'),
        findsOneWidget,
      );
    });
  });
}
