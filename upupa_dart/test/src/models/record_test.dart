// upupa_dart/test/src/models/record_test.dart
import 'package:test/test.dart';
import 'package:upupa_dart/src/models/record.dart';

void main() {
  group('Record model', () {
    test(
      'constructs with required and optional fields and supports operator []',
      () {
        final created = DateTime.utc(2026, 12, 1, 9, 0);
        final updated = DateTime.utc(2026, 12, 2, 10, 30);
        final record = Record(
          id: 'rec_1',
          collectionId: 'col_posts',
          collectionName: 'posts',
          created: created,
          updated: updated,
          data: {'title': 'Hello Upupa', 'views': 42},
        );

        expect(record.id, 'rec_1');
        expect(record.collectionId, 'col_posts');
        expect(record.collectionName, 'posts');
        expect(record.created, created);
        expect(record.updated, updated);
        expect(record.data, {'title': 'Hello Upupa', 'views': 42});
        expect(record['title'], 'Hello Upupa');
        expect(record['views'], 42);
        expect(record['missing'], isNull);
      },
    );

    test(
      'fromJson parses timestamps, data map, and handles nulls/missing data',
      () {
        final fullJson = {
          'id': 'rec_2',
          'collectionId': 'col_users',
          'collectionName': 'users',
          'created': '2026-12-01T10:00:00.000Z',
          'updated': '2026-12-01T11:00:00.000Z',
          'data': {'email': 'user@example.com'},
        };

        final parsed = Record.fromJson(fullJson);
        expect(parsed.id, 'rec_2');
        expect(parsed.collectionId, 'col_users');
        expect(parsed.collectionName, 'users');
        expect(parsed.created, DateTime.parse('2026-12-01T10:00:00.000Z'));
        expect(parsed.updated, DateTime.parse('2026-12-01T11:00:00.000Z'));
        expect(parsed['email'], 'user@example.com');

        final minimalJson = {
          'id': 'rec_3',
          'collectionId': null,
          'collectionName': null,
          'created': null,
          'updated': null,
          'data': null,
        };

        final parsedMinimal = Record.fromJson(minimalJson);
        expect(parsedMinimal.id, 'rec_3');
        expect(parsedMinimal.collectionId, isNull);
        expect(parsedMinimal.collectionName, isNull);
        expect(parsedMinimal.created, isNull);
        expect(parsedMinimal.updated, isNull);
        expect(parsedMinimal.data, isEmpty);
      },
    );

    test('toJson serializes all fields and formats DateTimes as ISO-8601', () {
      final created = DateTime.utc(2026, 12, 5, 14, 0);
      final record = Record(
        id: 'rec_4',
        collectionId: 'col_tasks',
        collectionName: 'tasks',
        created: created,
        updated: null,
        data: {'done': true},
      );

      expect(record.toJson(), {
        'id': 'rec_4',
        'collectionId': 'col_tasks',
        'collectionName': 'tasks',
        'created': created.toIso8601String(),
        'updated': null,
        'data': {'done': true},
      });
    });
  });
}
