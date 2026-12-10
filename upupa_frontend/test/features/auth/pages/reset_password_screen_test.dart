// upupa_frontend/test/features/auth/pages/reset_password_screen_test.dart
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:upupa_frontend/features/auth/pages/reset_password_screen.dart';

void main() {
  Widget buildTestWidget({String? initialToken}) {
    return MaterialApp(home: ResetPasswordScreen(initialToken: initialToken));
  }

  group('ResetPasswordScreen', () {
    testWidgets('renders title, instructions, fields, and submit button', (
      tester,
    ) async {
      await tester.pumpWidget(buildTestWidget());

      expect(find.text('Reset Password'), findsWidgets);
      expect(
        find.text(
          'Enter the reset token from your server console and your new password.',
        ),
        findsOneWidget,
      );
      expect(find.byType(TextField), findsNWidgets(2));
      expect(find.text('Reset Token'), findsOneWidget);
      expect(find.text('New Password'), findsOneWidget);
      expect(
        find.widgetWithText(ElevatedButton, 'Reset Password'),
        findsOneWidget,
      );
    });

    testWidgets('prepopulates token field when initialToken is provided', (
      tester,
    ) async {
      await tester.pumpWidget(buildTestWidget(initialToken: 'tok_12345'));

      expect(find.text('tok_12345'), findsOneWidget);
    });

    testWidgets('enters token and password and settles after submit', (
      tester,
    ) async {
      await tester.pumpWidget(buildTestWidget());

      await tester.enterText(
        find.widgetWithText(TextField, 'Reset Token'),
        '  tok_abc  ',
      );
      await tester.enterText(
        find.widgetWithText(TextField, 'New Password'),
        '  NewSecret123!  ',
      );
      await tester.tap(find.widgetWithText(ElevatedButton, 'Reset Password'));
      await tester.pumpAndSettle();

      expect(find.byType(CircularProgressIndicator), findsNothing);
      expect(
        find.widgetWithText(ElevatedButton, 'Reset Password'),
        findsOneWidget,
      );
    });
  });
}
