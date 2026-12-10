import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:upupa_frontend/features/collections/models/field.dart';
import 'package:upupa_frontend/features/collections/widgets/schema_field_tile.dart';

void main() {
  Widget buildTestWidget({
    required Field field,
    required VoidCallback onDelete,
  }) {
    return MaterialApp(
      home: Scaffold(
        body: SchemaFieldTile(field: field, onDelete: onDelete),
      ),
    );
  }

  group('SchemaFieldTile', () {
    testWidgets('renders capitalized name, type, and required status', (
      tester,
    ) async {
      var deleted = false;
      final field = Field(name: 'email', type: 'string', required: true);

      await tester.pumpWidget(
        buildTestWidget(field: field, onDelete: () => deleted = true),
      );

      expect(find.text('Email'), findsOneWidget);
      expect(find.text('Type: string | Required: Yes'), findsOneWidget);
      expect(find.byTooltip('Delete Field'), findsOneWidget);

      await tester.tap(find.byTooltip('Delete Field'));
      expect(deleted, isTrue);
    });

    testWidgets('renders default value when provided', (tester) async {
      final field = Field(
        name: 'role',
        type: 'string',
        required: false,
        defaultValue: 'user',
      );

      await tester.pumpWidget(buildTestWidget(field: field, onDelete: () {}));

      expect(find.text('Role'), findsOneWidget);
      expect(
        find.text('Type: string | Required: No | Default: user'),
        findsOneWidget,
      );
    });
  });
}
