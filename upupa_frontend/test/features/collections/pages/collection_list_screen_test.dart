// upupa_frontend/test/features/collections/pages/collection_list_screen_test.dart
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:upupa_frontend/features/auth/pages/profile_screen.dart';
import 'package:upupa_frontend/features/collections/pages/collection_list_screen.dart';
import 'package:upupa_frontend/features/collections/widgets/create_collection_dialog.dart';
import 'package:upupa_frontend/features/logs/pages/logs_screen.dart';

void main() {
  Widget buildTestWidget({Map<String, WidgetBuilder>? routes}) {
    return MaterialApp(
      home: const CollectionListScreen(),
      routes:
          routes ??
          {'/login': (context) => const Scaffold(body: Text('Login Route'))},
    );
  }

  group('CollectionListScreen', () {
    testWidgets('renders sidebar, loading state, and ProfileScreen initially', (
      tester,
    ) async {
      await tester.pumpWidget(buildTestWidget());

      expect(find.text('Upupa'), findsOneWidget);
      expect(find.text('Collections'), findsOneWidget);
      expect(find.text('New collection'), findsOneWidget);
      expect(find.byType(CircularProgressIndicator), findsOneWidget);
      expect(find.byType(ProfileScreen), findsOneWidget);

      await tester.pumpAndSettle();

      expect(find.byType(CircularProgressIndicator), findsNothing);
      expect(find.text('No collections'), findsOneWidget);
    });

    testWidgets('opens CreateCollectionDialog when New collection is tapped', (
      tester,
    ) async {
      await tester.pumpWidget(buildTestWidget());
      await tester.pumpAndSettle();

      await tester.tap(find.text('New collection'));
      await tester.pumpAndSettle();

      expect(find.byType(CreateCollectionDialog), findsOneWidget);
    });

    testWidgets(
      'switches main pane to LogsScreen when Request Logs is tapped',
      (tester) async {
        await tester.pumpWidget(buildTestWidget());
        await tester.pumpAndSettle();

        await tester.tap(find.byTooltip('Request Logs'));
        await tester.pumpAndSettle();

        expect(find.byType(LogsScreen), findsOneWidget);
      },
    );
  });
}
