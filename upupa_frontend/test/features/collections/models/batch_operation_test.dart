// upupa_frontend/test/features/collections/models/batch_operation_test.dart
import 'package:flutter_test/flutter_test.dart';
import 'package:upupa_frontend/features/collections/models/batch_operation.dart';

void main() {
  group('BatchActionExtension', () {
    test('returns expected string values', () {
      expect(BatchAction.create.value, 'create');
      expect(BatchAction.update.value, 'update');
      expect(BatchAction.delete.value, 'delete');
    });

    test(
      'fromString parses valid actions case-insensitively and trims whitespace',
      () {
        expect(BatchActionExtension.fromString('create'), BatchAction.create);
        expect(BatchActionExtension.fromString(' UPDATE '), BatchAction.update);
        expect(BatchActionExtension.fromString('Delete'), BatchAction.delete);
      },
    );

    test('fromString throws ArgumentError for unsupported action', () {
      expect(
        () => BatchActionExtension.fromString('upsert'),
        throwsA(isA<ArgumentError>()),
      );
    });
  });

  group('BatchOperation', () {
    test('create factory sets action and data and omits id in toJson', () {
      final op = BatchOperation.create({'title': 'Hello'});
      expect(op.action, BatchAction.create);
      expect(op.id, isNull);
      expect(op.data, {'title': 'Hello'});
      expect(op.toJson(), {
        'action': 'create',
        'data': {'title': 'Hello'},
      });
    });

    test('update factory sets action, id, and data', () {
      final op = BatchOperation.update('rec-1', {'title': 'Updated'});
      expect(op.action, BatchAction.update);
      expect(op.id, 'rec-1');
      expect(op.data, {'title': 'Updated'});
      expect(op.toJson(), {
        'action': 'update',
        'id': 'rec-1',
        'data': {'title': 'Updated'},
      });
    });

    test('delete factory sets action and id and omits data in toJson', () {
      final op = BatchOperation.delete('rec-9');
      expect(op.action, BatchAction.delete);
      expect(op.id, 'rec-9');
      expect(op.data, isNull);
      expect(op.toJson(), {'action': 'delete', 'id': 'rec-9'});
    });
  });

  group('BatchItemResult', () {
    test('fromJson parses successful result with nested record', () {
      final item = BatchItemResult.fromJson({
        'index': 0,
        'action': 'create',
        'id': 'r-1',
        'success': true,
        'error': null,
        'record': {
          'id': 'r-1',
          'collectionId': 'col-1',
          'created': '2026-01-01T00:00:00.000Z',
          'updated': '2026-01-02T00:00:00.000Z',
          'data': {'name': 'Item 1'},
        },
      });

      expect(item.index, 0);
      expect(item.action, 'create');
      expect(item.id, 'r-1');
      expect(item.success, isTrue);
      expect(item.error, isNull);
      expect(item.record, isNotNull);
      expect(item.record!.id, 'r-1');
      expect(item.record!.collectionID, 'col-1');
      expect(item.record!.data['name'], 'Item 1');
    });

    test('fromJson applies defaults when optional fields are missing', () {
      final item = BatchItemResult.fromJson({'error': 'Failed'});

      expect(item.index, 0);
      expect(item.action, '');
      expect(item.id, isNull);
      expect(item.success, isFalse);
      expect(item.error, 'Failed');
      expect(item.record, isNull);
    });
  });

  group('BatchResponse', () {
    test('fromJson parses summary and results list', () {
      final res = BatchResponse.fromJson({
        'atomic': true,
        'total': 2,
        'succeeded': 1,
        'failed': 1,
        'results': [
          {'index': 0, 'action': 'create', 'success': true},
          {'index': 1, 'action': 'delete', 'success': false, 'error': '404'},
        ],
      });

      expect(res.atomic, isTrue);
      expect(res.total, 2);
      expect(res.succeeded, 1);
      expect(res.failed, 1);
      expect(res.results, hasLength(2));
      expect(res.results[0].success, isTrue);
      expect(res.results[1].success, isFalse);
      expect(res.results[1].error, '404');
    });

    test(
      'fromJson uses results length as default total when total is null',
      () {
        final res = BatchResponse.fromJson({
          'results': [
            {'index': 0, 'action': 'create', 'success': true},
          ],
        });

        expect(res.atomic, isFalse);
        expect(res.total, 1);
        expect(res.succeeded, 0);
        expect(res.failed, 0);
      },
    );
  });
}
