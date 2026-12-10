// upupa_frontend/test/features/collections/models/record_test.dart
import 'package:flutter_test/flutter_test.dart';
import 'package:upupa_frontend/features/collections/models/record.dart';

void main() {
  group('Record', () {
    test('fromJson parses id, collectionId, timestamps, and data map', () {
      final record = Record.fromJson({
        'id': 'rec_101',
        'collectionId': 'col_posts',
        'created': '2026-06-01T10:00:00.000Z',
        'updated': '2026-06-01T11:30:00.000Z',
        'data': {'title': 'First Post', 'views': 42},
      });

      expect(record.id, 'rec_101');
      expect(record.collectionID, 'col_posts');
      expect(record.created, DateTime.parse('2026-06-01T10:00:00.000Z'));
      expect(record.updated, DateTime.parse('2026-06-01T11:30:00.000Z'));
      expect(record.data, {'title': 'First Post', 'views': 42});
    });

    test('toJson serializes record with collectionId key', () {
      final created = DateTime.utc(2026, 6, 1, 10, 0);
      final updated = DateTime.utc(2026, 6, 1, 12, 0);

      final record = Record(
        id: 'rec_202',
        collectionID: 'col_items',
        created: created,
        updated: updated,
        data: {'active': true},
      );

      final json = record.toJson();
      expect(json['id'], 'rec_202');
      expect(json['collectionId'], 'col_items');
      expect(json['created'], created.toIso8601String());
      expect(json['updated'], updated.toIso8601String());
      expect(json['data'], {'active': true});
    });
  });
}
