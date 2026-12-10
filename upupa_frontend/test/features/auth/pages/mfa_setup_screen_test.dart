// upupa_frontend/test/features/auth/pages/mfa_setup_screen_test.dart
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:upupa_frontend/features/auth/pages/mfa_setup_screen.dart';

void main() {
  Widget buildTestWidget() {
    return const MaterialApp(home: MfaSetupScreen());
  }

  group('MfaSetupScreen', () {
    testWidgets('renders title, description, and initial setup button', (
      tester,
    ) async {
      await tester.pumpWidget(buildTestWidget());

      expect(find.text('تنظیمات احراز هویت دو مرحله‌ای (MFA)'), findsOneWidget);
      expect(
        find.text(
          'با فعال‌سازی احراز هویت دو مرحله‌ای، امنیت حساب خود را افزایش دهید.',
        ),
        findsOneWidget,
      );
      expect(find.text('شروع راه‌اندازی MFA'), findsOneWidget);
      expect(find.byIcon(Icons.security), findsOneWidget);
    });

    testWidgets('handles setup button tap and settles cleanly', (tester) async {
      await tester.pumpWidget(buildTestWidget());

      await tester.tap(find.text('شروع راه‌اندازی MFA'));
      await tester.pumpAndSettle();

      expect(find.byType(CircularProgressIndicator), findsNothing);
      expect(find.text('شروع راه‌اندازی MFA'), findsOneWidget);
    });
  });
}
