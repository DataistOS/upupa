// upupa_frontend/test/features/collections/pages/collection_rules_screen_test.dart
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:upupa_frontend/features/collections/models/collection.dart';
import 'package:upupa_frontend/features/collections/models/rule.dart';
import 'package:upupa_frontend/features/collections/pages/collection_rules_screen.dart';

void main() {
  Collection buildCollection({
    String name = 'posts',
    bool system = false,
    List<Rule> rules = const [],
  }) {
    final now = DateTime.utc(2026, 6, 1);
    return Collection(
      id: 'col_1',
      name: name,
      type: 'base',
      system: system,
      created: now,
      updated: now,
      schema: const [],
      rules: rules,
    );
  }

  Widget buildTestWidget({
    required Collection collection,
    VoidCallback? onUpdate,
  }) {
    return MaterialApp(
      home: CollectionRulesScreen(
        collection: collection,
        onUpdate: onUpdate ?? () {},
      ),
    );
  }

  group('CollectionRulesScreen', () {
    testWidgets('shows system collection message and hides save button', (
      tester,
    ) async {
      final col = buildCollection(name: '_users', system: true);

      await tester.pumpWidget(buildTestWidget(collection: col));

      expect(find.text('API Rules / _users'), findsOneWidget);
      expect(
        find.text('Cannot modify the rules of system collections.'),
        findsOneWidget,
      );
      expect(find.byIcon(Icons.save), findsNothing);
    });

    testWidgets(
      'renders all five rule sections and populates initial conditions',
      (tester) async {
        final col = buildCollection(
          name: 'articles',
          rules: [
            Rule(
              name: 'List / Search rule',
              type: 'list',
              condition: 'published = true',
              action: '',
              enabled: true,
            ),
            Rule(
              name: 'Create rule',
              type: 'create',
              condition: '@request.auth.id != ""',
              action: '',
              enabled: true,
            ),
          ],
        );

        await tester.pumpWidget(buildTestWidget(collection: col));

        expect(find.text('API Rules / articles'), findsOneWidget);
        expect(
          find.text(
            'All rules follow the filter syntax and operators (e.g., @request.auth.id != "").',
          ),
          findsOneWidget,
        );

        expect(find.text('List / Search rule'), findsOneWidget);
        expect(find.text('View rule'), findsOneWidget);
        expect(find.text('Create rule'), findsOneWidget);
        expect(find.text('Update rule'), findsOneWidget);
        expect(find.text('Delete rule'), findsOneWidget);

        expect(find.byType(TextField), findsNWidgets(5));
        expect(find.text('published = true'), findsOneWidget);
        expect(find.text('@request.auth.id != ""'), findsOneWidget);
        expect(find.byIcon(Icons.save), findsOneWidget);
      },
    );

    testWidgets('edits a rule condition and settles save flow', (tester) async {
      final col = buildCollection(name: 'posts');

      await tester.pumpWidget(buildTestWidget(collection: col));

      final listField = find.byType(TextField).at(0);
      await tester.enterText(listField, 'status = "active"');

      await tester.tap(find.byTooltip('Save changes'));
      await tester.pumpAndSettle();

      expect(find.byType(CircularProgressIndicator), findsNothing);
      expect(find.byIcon(Icons.save), findsOneWidget);
    });
  });
}
