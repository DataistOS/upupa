// upupa_frontend/test/features/auth/pages/register_screen_test.dart
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:upupa_frontend/features/auth/pages/register_screen.dart';
import 'package:upupa_frontend/features/auth/widgets/register_form.dart';

void main() {
  Widget buildTestWidget({Map<String, WidgetBuilder>? routes}) {
    return MaterialApp(
      home: const RegisterScreen(),
      routes:
          routes ??
          {
            '/collections': (context) =>
                const Scaffold(body: Text('Collections Route')),
            '/login': (context) => const Scaffold(body: Text('Login Route')),
          },
    );
  }

  group('RegisterScreen', () {
    testWidgets('renders title and RegisterForm', (tester) async {
      await tester.pumpWidget(buildTestWidget());

      expect(
        find.descendant(
          of: find.byType(AppBar),
          matching: find.text('Register'),
        ),
        findsOneWidget,
      );
      expect(find.byType(RegisterForm), findsOneWidget);
      expect(
        tester.widget<RegisterForm>(find.byType(RegisterForm)).isLoading,
        isFalse,
      );
    });

    testWidgets('handles register submission and resets isLoading', (
      tester,
    ) async {
      await tester.pumpWidget(buildTestWidget());

      final form = tester.widget<RegisterForm>(find.byType(RegisterForm));
      form.onRegisterSubmit('newuser@example.com', 'Password123!');
      await tester.pumpAndSettle();

      expect(
        tester.widget<RegisterForm>(find.byType(RegisterForm)).isLoading,
        isFalse,
      );
    });
  });
}
