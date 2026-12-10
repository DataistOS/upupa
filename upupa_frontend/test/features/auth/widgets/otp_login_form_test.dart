// upupa_frontend/test/features/auth/widgets/otp_login_form_test.dart
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:upupa_frontend/features/auth/widgets/otp_login_form.dart';

void main() {
  Widget buildTestWidget({VoidCallback? onLoginSuccess}) {
    return MaterialApp(
      home: Scaffold(
        body: OtpLoginForm(onLoginSuccess: onLoginSuccess ?? () {}),
      ),
    );
  }

  group('OtpLoginForm', () {
    testWidgets(
      'renders title, email field, and request OTP button initially',
      (tester) async {
        await tester.pumpWidget(buildTestWidget());

        expect(find.text('ورود بدون رمز (OTP)'), findsOneWidget);
        expect(find.widgetWithText(TextField, 'ایمیل'), findsOneWidget);
        expect(
          find.widgetWithText(ElevatedButton, 'دریافت کد تایید'),
          findsOneWidget,
        );
        expect(find.widgetWithText(TextField, 'کد تایید ۶ رقمی'), findsNothing);
      },
    );

    testWidgets('handles OTP request tap and settles cleanly', (tester) async {
      await tester.pumpWidget(buildTestWidget());

      await tester.enterText(
        find.widgetWithText(TextField, 'ایمیل'),
        'user@example.com',
      );
      await tester.tap(find.widgetWithText(ElevatedButton, 'دریافت کد تایید'));
      await tester.pumpAndSettle();

      expect(find.byType(CircularProgressIndicator), findsNothing);
      expect(
        find.widgetWithText(ElevatedButton, 'دریافت کد تایید'),
        findsOneWidget,
      );
    });
  });
}
