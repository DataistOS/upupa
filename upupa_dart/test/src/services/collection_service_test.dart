// upupa_dart/test/src/services/collection_service_test.dart
import 'dart:convert';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:test/test.dart';
import 'package:upupa_dart/upupa_dart.dart';

void main() {
  group('CollectionService Tests', () {
    test('getCollections returns list of collections on success', () async {
      final mockClient = MockClient((request) async {
        if (request.url.path == '/api/v1/collections') {
          return http.Response(
            jsonEncode([
              {
                'id': '1',
                'name': 'posts',
                'type': 'base',
                'system': false,
                'created': '2026-01-01T00:00:00.000Z',
                'updated': '2026-01-01T00:00:00.000Z',
                'schema': [],
                'rules': [],
              },
            ]),
            200,
            headers: {'content-type': 'application/json'},
          );
        }
        return http.Response('Not Found', 404);
      });

      final client = UpupaClient(
        'http://localhost:8090',
        httpClient: mockClient,
      );

      final collections = await client.collections.getCollections();

      expect(collections.length, 1);
      expect(collections[0].name, 'posts');
      client.dispose();
    });

    test('createCollection creates a collection successfully', () async {
      final mockClient = MockClient((request) async {
        if (request.url.path == '/api/v1/collections' &&
            request.method == 'POST') {
          return http.Response(
            jsonEncode({
              'id': '2',
              'name': 'comments',
              'type': 'base',
              'system': false,
              'created': '2026-01-01T00:00:00.000Z',
              'updated': '2026-01-01T00:00:00.000Z',
              'schema': [],
              'rules': [],
            }),
            201,
            headers: {'content-type': 'application/json'},
          );
        }
        return http.Response('Not Found', 404);
      });

      final client = UpupaClient(
        'http://localhost:8090',
        httpClient: mockClient,
      );

      final collection = await client.collections.createCollection('comments');

      expect(collection.id, '2');
      expect(collection.name, 'comments');
      client.dispose();
    });

    test('deleteCollection deletes a collection successfully', () async {
      final mockClient = MockClient((request) async {
        if (request.url.path == '/api/v1/collections/posts' &&
            request.method == 'DELETE') {
          return http.Response('', 204);
        }
        return http.Response('Not Found', 404);
      });

      final client = UpupaClient(
        'http://localhost:8090',
        httpClient: mockClient,
      );

      await expectLater(
        client.collections.deleteCollection('posts'),
        completes,
      );
      client.dispose();
    });
  });
}
