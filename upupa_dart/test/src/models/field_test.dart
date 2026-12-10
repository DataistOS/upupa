// upupa_dart/test/src/models/field_test.dart
import 'package:test/test.dart';
import 'package:upupa_dart/src/models/field.dart';

void main() {
  group('Field model', () {
    test('constructs with required and default values', () {
      final field = Field(name: 'title', type: 'text');

      expect(field.name, 'title');
      expect(field.type, 'text');
      expect(field.required, isFalse);
      expect(field.defaultValue, isNull);
      expect(field.options, isNull);
      expect(field.collectionId, isNull);
    });

    test(
      'fromJson parses full payload and falls back on missing/null fields',
      () {
        final fullJson = {
          'name': 'author',
          'type': 'relation',
          'required': true,
          'defaultValue': 'user_1',
          'options': {'maxSelect': 1},
          'collectionId': 'col_users',
        };

        final parsedFull = Field.fromJson(fullJson);
        expect(parsedFull.name, 'author');
        expect(parsedFull.type, 'relation');
        expect(parsedFull.required, isTrue);
        expect(parsedFull.defaultValue, 'user_1');
        expect(parsedFull.options, {'maxSelect': 1});
        expect(parsedFull.collectionId, 'col_users');

        final emptyParsed = Field.fromJson({});
        expect(emptyParsed.name, '');
        expect(emptyParsed.type, 'text');
        expect(emptyParsed.required, isFalse);
        expect(emptyParsed.defaultValue, isNull);
        expect(emptyParsed.options, isNull);
        expect(emptyParsed.collectionId, isNull);
      },
    );

    test('toJson omits null optional fields and includes non-null ones', () {
      final minimalField = Field(name: 'slug', type: 'text');
      expect(minimalField.toJson(), {
        'name': 'slug',
        'type': 'text',
        'required': false,
      });

      final detailedField = Field(
        name: 'status',
        type: 'select',
        required: true,
        defaultValue: 'draft',
        options: {
          'values': ['draft', 'published'],
        },
        collectionId: 'col_posts',
      );
      expect(detailedField.toJson(), {
        'name': 'status',
        'type': 'select',
        'required': true,
        'defaultValue': 'draft',
        'options': {
          'values': ['draft', 'published'],
        },
        'collectionId': 'col_posts',
      });
    });
  });
}
