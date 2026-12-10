// upupa_frontend/test/features/collections/models/collection_test.dart
import 'package:flutter_test/flutter_test.dart';
import 'package:upupa_frontend/features/collections/models/collection.dart';
import 'package:upupa_frontend/features/collections/models/collection_index.dart';
import 'package:upupa_frontend/features/collections/models/field.dart';
import 'package:upupa_frontend/features/collections/models/rule.dart';

void main() {
  group('Collection', () {
    test('type getters reflect base, auth, and view accurately', () {
      final created = DateTime.utc(2026, 1, 1);
      final updated = DateTime.utc(2026, 1, 2);

      final baseCol = Collection(
        id: '1',
        name: 'posts',
        system: false,
        created: created,
        updated: updated,
        schema: const [],
        rules: const [],
      );
      expect(baseCol.isBase, isTrue);
      expect(baseCol.isAuth, isFalse);
      expect(baseCol.isView, isFalse);

      final emptyTypeCol = Collection(
        id: '2',
        name: 'empty_type',
        type: '',
        system: false,
        created: created,
        updated: updated,
        schema: const [],
        rules: const [],
      );
      expect(emptyTypeCol.isBase, isTrue);

      final authCol = Collection(
        id: '3',
        name: 'users',
        type: 'auth',
        system: true,
        created: created,
        updated: updated,
        schema: const [],
        rules: const [],
      );
      expect(authCol.isAuth, isTrue);
      expect(authCol.isBase, isFalse);

      final viewCol = Collection(
        id: '4',
        name: 'summary',
        type: 'view',
        system: false,
        created: created,
        updated: updated,
        schema: const [],
        rules: const [],
      );
      expect(viewCol.isView, isTrue);
      expect(viewCol.isBase, isFalse);
    });

    test(
      'fromJson and toJson round-trip schema, rules, indexes, and counts',
      () {
        final jsonMap = {
          'id': 'col_1',
          'name': 'articles',
          'type': ' AUTH ',
          'system': false,
          'created': '2026-04-10T08:00:00.000Z',
          'updated': '2026-04-11T09:00:00.000Z',
          'recordCount': 7,
          'schema': [
            {'name': 'title', 'type': 'text', 'required': true},
          ],
          'rules': [
            {
              'name': 'list_rule',
              'type': 'list',
              'condition': '@request.auth.id != ""',
              'action': 'allow',
              'enabled': true,
            },
          ],
          'indexes': [
            {
              'name': 'idx_articles_title',
              'fields': ['title'],
              'unique': true,
            },
          ],
        };

        final col = Collection.fromJson(jsonMap);
        expect(col.id, 'col_1');
        expect(col.name, 'articles');
        expect(col.type, 'auth');
        expect(col.isAuth, isTrue);
        expect(col.system, isFalse);
        expect(col.created, DateTime.parse('2026-04-10T08:00:00.000Z'));
        expect(col.updated, DateTime.parse('2026-04-11T09:00:00.000Z'));
        expect(col.recordCount, 7);
        expect(col.schema, hasLength(1));
        expect(col.schema.first, isA<Field>());
        expect(col.schema.first.name, 'title');
        expect(col.rules, hasLength(1));
        expect(col.rules.first, isA<Rule>());
        expect(col.rules.first.name, 'list_rule');
        expect(col.indexes, hasLength(1));
        expect(col.indexes.first, isA<CollectionIndex>());
        expect(col.indexes.first.unique, isTrue);

        final exported = col.toJson();
        expect(exported['id'], 'col_1');
        expect(exported['type'], 'auth');
        expect(exported['recordCount'], 7);
        expect((exported['schema'] as List), hasLength(1));
        expect((exported['rules'] as List), hasLength(1));
        expect((exported['indexes'] as List), hasLength(1));
      },
    );
  });
}
