// upupa_frontend/test/features/collections/pages/collection_schema_screen_test.dart
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:upupa_frontend/features/collections/models/collection.dart';
import 'package:upupa_frontend/features/collections/models/collection_index.dart';
import 'package:upupa_frontend/features/collections/models/field.dart';
import 'package:upupa_frontend/features/collections/pages/collection_schema_screen.dart';

void main() {
  Collection buildCollection({
    String name = 'posts',
    String type = 'base',
    bool system = false,
    List<Field> schema = const [],
    List<CollectionIndex> indexes = const [],
  }) {
    final now = DateTime.utc(2026, 6, 1);
    return Collection(
      id: 'col_1',
      name: name,
      type: type,
      system: system,
      created: now,
      updated: now,
      schema: schema,
      rules: const [],
      indexes: indexes,
    );
  }

  Widget buildTestWidget({
    required Collection collection,
    VoidCallback? onUpdate,
  }) {
    return MaterialApp(
      home: CollectionSchemaScreen(
        collection: collection,
        onUpdate: onUpdate ?? () {},
      ),
    );
  }

  group('CollectionSchemaScreen', () {
    testWidgets(
      'shows system message and disables save for system collection',
      (tester) async {
        final col = buildCollection(name: '_system', system: true);

        await tester.pumpWidget(buildTestWidget(collection: col));
        await tester.pumpAndSettle();

        expect(find.text('_system Schema'), findsOneWidget);
        expect(
          find.text('Cannot modify the schema of system collections.'),
          findsOneWidget,
        );
        expect(find.byType(FloatingActionButton), findsNothing);

        final saveButton = tester.widget<IconButton>(
          find.ancestor(
            of: find.byIcon(Icons.save),
            matching: find.byType(IconButton),
          ),
        );
        expect(saveButton.onPressed, isNull);
      },
    );

    testWidgets(
      'renders fields tab, type selector, and switches to auth fields',
      (tester) async {
        final col = buildCollection(
          name: 'members',
          type: 'base',
          schema: [Field(name: 'username', type: 'text', required: true)],
        );

        await tester.pumpWidget(buildTestWidget(collection: col));
        await tester.pumpAndSettle();

        expect(find.text('members Schema'), findsOneWidget);
        expect(find.text('Fields (1)'), findsOneWidget);
        expect(find.text('Indexes (0)'), findsOneWidget);
        expect(find.text('Username'), findsOneWidget);
        expect(find.byTooltip('Add Field'), findsOneWidget);

        await tester.tap(find.byType(DropdownButton<String>));
        await tester.pumpAndSettle();

        await tester.tap(find.text('AUTH').last);
        await tester.pumpAndSettle();

        expect(find.text('Fields (3)'), findsOneWidget);
        expect(find.text('Email'), findsOneWidget);
        expect(find.text('PasswordHash'), findsOneWidget);
      },
    );

    testWidgets('switches to indexes tab and adds/deletes an index', (
      tester,
    ) async {
      final col = buildCollection(
        name: 'items',
        schema: [Field(name: 'slug', type: 'text')],
      );

      await tester.pumpWidget(buildTestWidget(collection: col));
      await tester.pumpAndSettle();

      await tester.tap(find.text('Indexes (0)'));
      await tester.pumpAndSettle();

      expect(
        find.text('No indexes defined yet. Tap + to add an index.'),
        findsOneWidget,
      );
      expect(find.byTooltip('Add Index'), findsOneWidget);

      await tester.tap(find.byTooltip('Add Index'));
      await tester.pumpAndSettle();

      expect(find.text('Add Index'), findsWidgets);
      await tester.enterText(
        find.widgetWithText(TextField, 'Index Name (optional)'),
        'idx_items_slug',
      );
      await tester.tap(find.widgetWithText(ElevatedButton, 'Add'));
      await tester.pumpAndSettle();

      expect(find.text('Indexes (1)'), findsOneWidget);
      expect(find.text('idx_items_slug'), findsOneWidget);

      await tester.tap(find.byIcon(Icons.delete_outline));
      await tester.pumpAndSettle();

      expect(find.text('Indexes (0)'), findsOneWidget);
      expect(find.text('idx_items_slug'), findsNothing);
    });
  });
}
