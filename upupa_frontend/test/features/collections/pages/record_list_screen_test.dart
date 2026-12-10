// upupa_frontend/test/features/collections/pages/record_list_screen_test.dart
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:upupa_frontend/features/collections/models/collection.dart';
import 'package:upupa_frontend/features/collections/models/field.dart';
import 'package:upupa_frontend/features/collections/pages/record_list_screen.dart';

void main() {
  Collection buildCollection({
    String name = 'articles',
    String type = 'base',
    List<Field> schema = const [],
  }) {
    final now = DateTime.utc(2026, 6, 1);
    return Collection(
      id: 'col_articles',
      name: name,
      type: type,
      system: false,
      created: now,
      updated: now,
      schema: schema,
      rules: const [],
    );
  }

  Widget buildTestWidget({required Collection collection}) {
    return MaterialApp(home: RecordListScreen(collection: collection));
  }

  group('RecordListScreen', () {
    testWidgets(
      'renders header, search box, pagination, and FAB for non-view collection',
      (tester) async {
        final col = buildCollection(
          name: 'articles',
          type: 'base',
          schema: [Field(name: 'title', type: 'text')],
        );

        await tester.pumpWidget(buildTestWidget(collection: col));

        expect(find.text('articles Records'), findsOneWidget);
        expect(
          find.widgetWithText(TextField, 'Search in records...'),
          findsOneWidget,
        );
        expect(find.text('Page 1'), findsOneWidget);
        expect(find.text('Previous'), findsOneWidget);
        expect(find.text('Next'), findsOneWidget);
        expect(find.byTooltip('Create New Record'), findsOneWidget);
        expect(find.byType(CircularProgressIndicator), findsOneWidget);

        await tester.pumpAndSettle();

        expect(find.byType(CircularProgressIndicator), findsNothing);
        expect(find.textContaining('Error loading records:'), findsOneWidget);
      },
    );

    testWidgets('hides Create New Record FAB when collection is a view', (
      tester,
    ) async {
      final viewCol = buildCollection(name: 'active_users_view', type: 'view');

      await tester.pumpWidget(buildTestWidget(collection: viewCol));
      await tester.pumpAndSettle();

      expect(find.text('active_users_view Records'), findsOneWidget);
      expect(find.byTooltip('Create New Record'), findsNothing);
    });

    testWidgets('toggles between table view and list view modes', (
      tester,
    ) async {
      final col = buildCollection(name: 'posts', type: 'base');

      await tester.pumpWidget(buildTestWidget(collection: col));
      await tester.pumpAndSettle();

      expect(find.byTooltip('Switch to List View'), findsOneWidget);

      await tester.tap(find.byTooltip('Switch to List View'));
      await tester.pump();

      expect(find.byTooltip('Switch to Table View'), findsOneWidget);
    });

    testWidgets('submits search query and clears search input', (tester) async {
      final col = buildCollection(
        name: 'posts',
        type: 'base',
        schema: [Field(name: 'title', type: 'text')],
      );

      await tester.pumpWidget(buildTestWidget(collection: col));
      await tester.pumpAndSettle();

      final searchField = find.widgetWithText(
        TextField,
        'Search in records...',
      );
      await tester.enterText(searchField, 'flutter');
      await tester.testTextInput.receiveAction(TextInputAction.done);
      await tester.pumpAndSettle();

      expect(find.text('flutter'), findsOneWidget);

      await tester.tap(find.byIcon(Icons.clear));
      await tester.pumpAndSettle();

      expect(find.text('flutter'), findsNothing);
    });
  });
}
