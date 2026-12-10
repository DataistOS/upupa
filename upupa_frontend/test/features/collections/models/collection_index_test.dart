// upupa_frontend/test/features/collections/models/collection_index_test.dart
import 'package:flutter_test/flutter_test.dart';
import 'package:upupa_frontend/features/collections/models/collection_index.dart';

void main() {
  group('CollectionIndex', () {
    test('constructs with default unique as false', () {
      final idx = CollectionIndex(name: 'idx_email', fields: ['email']);

      expect(idx.name, 'idx_email');
      expect(idx.fields, ['email']);
      expect(idx.unique, isFalse);
    });

    test('fromJson parses fields and unique flag', () {
      final idx = CollectionIndex.fromJson({
        'name': 'idx_slug_tenant',
        'fields': ['slug', 'tenant_id'],
        'unique': true,
      });

      expect(idx.name, 'idx_slug_tenant');
      expect(idx.fields, ['slug', 'tenant_id']);
      expect(idx.unique, isTrue);
    });

    test('fromJson applies defaults when fields and unique are omitted', () {
      final idx = CollectionIndex.fromJson({});

      expect(idx.name, '');
      expect(idx.fields, isEmpty);
      expect(idx.unique, isFalse);
    });

    test('toJson serializes index properties', () {
      final idx = CollectionIndex(
        name: 'idx_code',
        fields: ['code'],
        unique: true,
      );

      expect(idx.toJson(), {
        'name': 'idx_code',
        'fields': ['code'],
        'unique': true,
      });
    });
  });
}
