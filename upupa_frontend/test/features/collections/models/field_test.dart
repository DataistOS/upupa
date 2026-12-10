// upupa_frontend/test/features/collections/models/field_test.dart
import 'package:flutter_test/flutter_test.dart';
import 'package:upupa_frontend/features/collections/models/field.dart';

void main() {
  group('Field', () {
    test('constructs with default required as false', () {
      final field = Field(name: 'title', type: 'text');

      expect(field.name, 'title');
      expect(field.type, 'text');
      expect(field.required, isFalse);
      expect(field.defaultValue, isNull);
      expect(field.collectionId, isNull);
      expect(field.options, isNull);
    });

    test(
      'fromJson and toJson serialize required, relation, and options fields',
      () {
        final json = {
          'name': 'author',
          'type': 'relation',
          'required': true,
          'defaultValue': 'default_user',
          'collectionId': 'users_col',
          'options': {'maxSelect': 1},
        };

        final field = Field.fromJson(json);
        expect(field.name, 'author');
        expect(field.type, 'relation');
        expect(field.required, isTrue);
        expect(field.defaultValue, 'default_user');
        expect(field.collectionId, 'users_col');
        expect(field.options, {'maxSelect': 1});

        final serialized = field.toJson();
        expect(serialized['name'], 'author');
        expect(serialized['type'], 'relation');
        expect(serialized['required'], isTrue);
        expect(serialized['defaultValue'], 'default_user');
        expect(serialized['collectionId'], 'users_col');
        expect(serialized['options'], {'maxSelect': 1});
      },
    );

    test('fromJson defaults required to false when omitted', () {
      final field = Field.fromJson({'name': 'notes', 'type': 'text'});

      expect(field.required, isFalse);
    });
  });
}
