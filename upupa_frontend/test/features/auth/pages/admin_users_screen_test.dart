// upupa_frontend/test/features/auth/pages/admin_users_screen_test.dart
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:upupa_frontend/features/auth/pages/admin_users_screen.dart';

void main() {
  Widget buildTestWidget({VoidCallback? onImpersonateSuccess}) {
    return MaterialApp(
      home: AdminUsersScreen(
        onImpersonateSuccess: onImpersonateSuccess ?? () {},
      ),
    );
  }

  group('AdminUsersScreen', () {
    testWidgets('renders header, description, and mock users list', (
      tester,
    ) async {
      await tester.pumpWidget(buildTestWidget());

      expect(
        find.text('مدیریت کاربران و جعل هویت (Impersonation)'),
        findsOneWidget,
      );
      expect(
        find.text(
          'به عنوان مدیر سیستم، می‌توانید جهت عیب‌یابی به حساب هر کاربر وارد شوید:',
        ),
        findsOneWidget,
      );

      expect(find.text('alice@example.com'), findsOneWidget);
      expect(find.text('ID: user_01'), findsOneWidget);

      expect(find.text('bob@example.com'), findsOneWidget);
      expect(find.text('ID: user_02'), findsOneWidget);

      expect(find.text('charlie@example.com'), findsOneWidget);
      expect(find.text('ID: user_03'), findsOneWidget);

      expect(find.text('ورود به عنوان کاربر'), findsNWidgets(3));
    });

    testWidgets('handles impersonate button tap and settles cleanly', (
      tester,
    ) async {
      await tester.pumpWidget(buildTestWidget());

      final firstButton = find
          .widgetWithText(ElevatedButton, 'ورود به عنوان کاربر')
          .first;

      await tester.tap(firstButton);
      await tester.pumpAndSettle();

      expect(find.byType(CircularProgressIndicator), findsNothing);
      expect(find.text('alice@example.com'), findsOneWidget);
    });
  });
}
