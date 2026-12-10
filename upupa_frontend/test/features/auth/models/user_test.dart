// upupa_frontend/test/features/auth/models/user_test.dart
import 'package:flutter_test/flutter_test.dart';
import 'package:upupa_frontend/features/auth/models/user.dart';

void main() {
  group('User', () {
    test('constructs with default isAdmin as false', () {
      final created = DateTime.utc(2026, 1, 10, 8, 30);
      final updated = DateTime.utc(2026, 1, 11, 9, 45);

      final user = User(
        id: 'u-1',
        email: 'user@example.com',
        created: created,
        updated: updated,
      );

      expect(user.id, 'u-1');
      expect(user.email, 'user@example.com');
      expect(user.created, created);
      expect(user.updated, updated);
      expect(user.isAdmin, isFalse);
    });

    test('fromJson parses fields and converts timestamps to local time', () {
      const createdIso = '2026-05-01T12:00:00.000Z';
      const updatedIso = '2026-05-02T15:30:00.000Z';

      final user = User.fromJson({
        'id': 'u-42',
        'email': 'admin@example.com',
        'created': createdIso,
        'updated': updatedIso,
        'is_admin': true,
      });

      expect(user.id, 'u-42');
      expect(user.email, 'admin@example.com');
      expect(user.created, DateTime.parse(createdIso).toLocal());
      expect(user.updated, DateTime.parse(updatedIso).toLocal());
      expect(user.isAdmin, isTrue);
    });

    test(
      'fromJson defaults isAdmin to false when is_admin is omitted or null',
      () {
        final withoutKey = User.fromJson({
          'id': 'u-2',
          'email': 'no-key@example.com',
          'created': '2026-05-01T00:00:00.000Z',
          'updated': '2026-05-01T00:00:00.000Z',
        });

        final withNull = User.fromJson({
          'id': 'u-3',
          'email': 'null-key@example.com',
          'created': '2026-05-01T00:00:00.000Z',
          'updated': '2026-05-01T00:00:00.000Z',
          'is_admin': null,
        });

        expect(withoutKey.isAdmin, isFalse);
        expect(withNull.isAdmin, isFalse);
      },
    );

    test('toJson serializes all fields accurately', () {
      final created = DateTime.utc(2026, 3, 15, 10, 20, 30);
      final updated = DateTime.utc(2026, 3, 16, 11, 25, 35);

      final user = User(
        id: 'u-99',
        email: 'export@example.com',
        created: created,
        updated: updated,
        isAdmin: true,
      );

      final json = user.toJson();

      expect(json['id'], 'u-99');
      expect(json['email'], 'export@example.com');
      expect(json['created'], created.toIso8601String());
      expect(json['updated'], updated.toIso8601String());
      expect(json['is_admin'], isTrue);
    });
  });
}
