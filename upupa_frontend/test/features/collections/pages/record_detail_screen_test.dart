// upupa_frontend/test/features/collections/pages/record_detail_screen_test.dart
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:upupa_frontend/features/collections/models/collection.dart';
import 'package:upupa_frontend/features/collections/models/field.dart';
import 'package:upupa_frontend/features/collections/pages/record_detail_screen.dart';
import 'package:upupa_frontend/features/collections/widgets/record_form.dart';

void main() {
  Collection buildCollection({
    String name = 'posts',
    List<Field> schema = const [],
  }) {
    final now = DateTime.utc(2026, 6, 1);
    return Collection(
      id: 'col_1',
      name: name,
      type: 'base',
      system: false,
      created: now,
      updated: now,
      schema: schema,
      rules: const [],
    );
  }

  Widget buildTestWidget({required Collection collection, String? recordId}) {
    return MaterialApp(
      home: RecordDetailScreen(collection: collection, recordId: recordId),
    );
  }

  group('RecordDetailScreen', () {
    testWidgets(
      'renders New Record title and RecordForm when recordId is null',
      (tester) async {
        final col = buildCollection(
          schema: [Field(name: 'title', type: 'text', required: true)],
        );

        await tester.pumpWidget(buildTestWidget(collection: col));

        expect(find.text('New Record'), findsOneWidget);
        expect(find.byType(RecordForm), findsOneWidget);
        expect(find.byIcon(Icons.save), findsOneWidget);
        expect(find.byType(CircularProgressIndicator), findsNothing);
      },
    );

    testWidgets('triggers save flow for a new record and settles cleanly', (
      tester,
    ) async {
      final col = buildCollection(
        schema: [Field(name: 'title', type: 'text')],
      );

      await tester.pumpWidget(buildTestWidget(collection: col));

      await tester.tap(find.byIcon(Icons.save));
      await tester.pumpAndSettle();

      expect(find.byType(CircularProgressIndicator), findsNothing);
      expect(find.byType(RecordForm), findsOneWidget);
      expect(find.byIcon(Icons.save), findsOneWidget);
    });

    testWidgets('shows initial loading indicator when recordId is provided', (
      tester,
    ) async {
      final col = buildCollection(
        schema: [Field(name: 'title', type: 'text')],
      );

      await tester.pumpWidget(
        buildTestWidget(collection: col, recordId: 'rec_123'),
      );

      expect(find.text('Edit Record'), findsOneWidget);
      expect(find.byType(CircularProgressIndicator), findsWidgets);
      expect(find.byType(RecordForm), findsNothing);

      await tester.pumpAndSettle();

      expect(find.byType(RecordForm), findsOneWidget);
    });
  });
}
