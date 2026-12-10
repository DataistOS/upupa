// upupa_frontend/test/features/auth/pages/profile_screen_test.dart
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:upupa_frontend/features/auth/pages/profile_screen.dart';

void main() {
  Widget buildTestWidget() {
    return const MaterialApp(home: ProfileScreen());
  }

  group('ProfileScreen', () {
    testWidgets('renders header, profile card, stats cards, and form fields', (
      tester,
    ) async {
      await tester.pumpWidget(buildTestWidget());

      expect(find.text('User Profile & System Overview'), findsOneWidget);
      expect(find.text('Administrator'), findsOneWidget);
      expect(find.text('System Owner / Upupa Dashboard'), findsOneWidget);

      expect(find.text('Total Collections'), findsOneWidget);
      expect(find.text('3'), findsOneWidget);
      expect(find.text('Total Records'), findsOneWidget);
      expect(find.text('12'), findsOneWidget);

      expect(find.text('Account Settings'), findsOneWidget);
      expect(
        find.widgetWithText(TextFormField, 'Email Address'),
        findsOneWidget,
      );
      expect(
        find.widgetWithText(TextFormField, 'New Password (Optional)'),
        findsOneWidget,
      );
      expect(find.text('admin@upupa.local'), findsOneWidget);
      expect(
        find.widgetWithText(ElevatedButton, 'Save Changes'),
        findsOneWidget,
      );
    });

    testWidgets('shows validation error when email is empty', (tester) async {
      await tester.pumpWidget(buildTestWidget());

      final emailField = find.widgetWithText(TextFormField, 'Email Address');
      await tester.enterText(emailField, '');
      await tester.tap(find.widgetWithText(ElevatedButton, 'Save Changes'));
      await tester.pump();

      expect(find.text('Please enter your email'), findsOneWidget);
      expect(find.byType(CircularProgressIndicator), findsNothing);
    });

    testWidgets('saves profile after delay and displays success snackbar', (
      tester,
    ) async {
      await tester.pumpWidget(buildTestWidget());

      final passwordField = find.widgetWithText(
        TextFormField,
        'New Password (Optional)',
      );
      await tester.enterText(passwordField, 'new-secret-pass');

      await tester.tap(find.widgetWithText(ElevatedButton, 'Save Changes'));
      await tester.pump();

      expect(find.byType(CircularProgressIndicator), findsOneWidget);
      expect(find.widgetWithText(ElevatedButton, 'Save Changes'), findsNothing);

      await tester.pump(const Duration(seconds: 1));
      await tester.pump();

      expect(find.byType(CircularProgressIndicator), findsNothing);
      expect(
        find.widgetWithText(ElevatedButton, 'Save Changes'),
        findsOneWidget,
      );
      expect(find.text('Profile updated successfully!'), findsOneWidget);

      await tester.pumpAndSettle();
    });
  });
}
