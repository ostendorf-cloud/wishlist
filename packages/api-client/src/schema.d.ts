// Generated from api/openapi.yaml by `task generate:web-client`. Do not edit.

export interface paths {
    "/auth/signup": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Sign up
         * @description Creates an account and signs it in. Signup is always open.
         */
        post: operations["signup"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/auth/login": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Log in
         * @description Checks the password and starts a session.
         */
        post: operations["login"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/auth/logout": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Log out
         * @description Ends the session and clears the cookies.
         */
        post: operations["logout"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/me": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Get the signed-in owner
         * @description The owner of the session.
         */
        get: operations["getMe"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/lists": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * List the lists of the owner
         * @description The lists of the owner, the newest first.
         */
        get: operations["listLists"];
        put?: never;
        /**
         * Create a list
         * @description Creates a list. It is not shared until the owner turns sharing on.
         */
        post: operations["createList"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/lists/{list_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                list_id: components["parameters"]["ListId"];
            };
            cookie?: never;
        };
        /**
         * Get a list with its wishes
         * @description The list and its wishes, in the order of the list.
         */
        get: operations["getList"];
        put?: never;
        post?: never;
        /**
         * Delete a list
         * @description Deletes the list with its wishes. Every share link of it stops working.
         */
        delete: operations["deleteList"];
        options?: never;
        head?: never;
        /**
         * Change a list
         * @description Changes the fields that the body names. An empty `event_date` clears the date.
         */
        patch: operations["updateList"];
        trace?: never;
    };
    "/lists/{list_id}/share": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                list_id: components["parameters"]["ListId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Set or rotate the share link
         * @description Gives the list a new share token. A token handed out before stops working.
         */
        post: operations["shareList"];
        /**
         * Turn the share link off
         * @description Removes the share token. The old link answers `not_found` from then on.
         */
        delete: operations["unshareList"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/lists/{list_id}/wishes": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                list_id: components["parameters"]["ListId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Add a wish to a list
         * @description Adds a wish at the end of the list.
         */
        post: operations["createWish"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/wishes/{wish_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        /**
         * Get a wish
         * @description One wish of the owner.
         */
        get: operations["getWish"];
        put?: never;
        post?: never;
        /**
         * Delete a wish
         * @description Deletes the wish.
         */
        delete: operations["deleteWish"];
        options?: never;
        head?: never;
        /**
         * Change a wish
         * @description Changes the fields that the body names. `clear_price` removes the price.
         */
        patch: operations["updateWish"];
        trace?: never;
    };
    "/wishes/{wish_id}/picture": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        /**
         * Get the picture of a wish
         * @description The bytes of the picture of a wish of the owner. The answer carries an `ETag`, and a request with a matching `If-None-Match` gets `304`. A wish without a picture, a wish of another owner and a missing object give the same `404`.
         */
        get: operations["getWishPicture"];
        /**
         * Set the picture of a wish
         * @description Stores the body as the picture of the wish and replaces the one it had. The body is the raw file, not a form. Send it as `application/octet-stream` or as any `image/*` type. The server ignores the type of the request and decides from the bytes. Answers `503` with `pictures_off` when the server runs without an object store.
         */
        put: operations["setWishPicture"];
        post?: never;
        /**
         * Remove the picture of a wish
         * @description Removes the picture. A wish without a picture answers the same, so a repeated call is safe.
         */
        delete: operations["deleteWishPicture"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/shared/{token}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
            };
            cookie?: never;
        };
        /**
         * Open a shared list
         * @description The list and its wishes with what is still available, and the reservations of the viewer, and the pledges of every guest. Mints the guest key on the first visit.
         */
        get: operations["getSharedList"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/shared/{token}/wishes/{wish_id}/reservation": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        get?: never;
        /**
         * Reserve a wish
         * @description Takes a number of pieces of the wish. A second call of the same guest changes the first reservation. A closed list refuses.
         */
        put: operations["reserveWish"];
        post?: never;
        /**
         * Release a reservation
         * @description Gives back the reservation of this guest. Works on a closed list too. Another guest's reservation is never touched.
         */
        delete: operations["releaseWish"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/shared/{token}/wishes/{wish_id}/picture": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        /**
         * Get the picture of a shared wish
         * @description The bytes of the picture of a wish on a shared list. It sets no cookie, reads no guest key and does not look at reservations, so a taken wish and a free wish give the same answer. A token that opens nothing, a wish of another list, an archived wish, a wish without a picture and a missing object all give the same `404`.
         */
        get: operations["getSharedWishPicture"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/shared/{token}/wishes/{wish_id}/pledge": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        get?: never;
        /**
         * Pledge an amount for a wish
         * @description Adds the amount of the guest to the pledges of a wish with one piece and a price. A second call of the same guest replaces the amount and the name. The pledges of all guests may not exceed the price, or the answer is `not_available`. A wish with a reservation answers `has_reservation`, a wish that cannot take pledges answers `not_pledgeable`, and a closed list refuses. Lowering a pledge always works on an open list.
         */
        put: operations["pledgeWish"];
        post?: never;
        /**
         * Withdraw a pledge
         * @description Removes the pledge of this guest. Works on a closed list too. Another guest's pledge is never touched.
         */
        delete: operations["withdrawPledge"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
}
export type webhooks = Record<string, never>;
export interface components {
    schemas: {
        /**
         * @description The stable code of an error.
         * @enum {string}
         */
        ErrorCode: "unauthenticated" | "forbidden" | "origin_not_allowed" | "not_found" | "validation_failed" | "conflict" | "email_taken" | "list_closed" | "not_available" | "has_reservation" | "has_pledge" | "not_pledgeable" | "payload_too_large" | "rate_limited" | "pictures_off" | "internal";
        /** @enum {string} */
        FieldErrorCode: "required" | "invalid_format" | "too_long" | "too_short" | "out_of_range" | "unsupported_type";
        FieldError: {
            field: string;
            code: components["schemas"]["FieldErrorCode"];
        };
        Problem: {
            /** @example about:blank */
            type: string;
            title: string;
            status: number;
            code: components["schemas"]["ErrorCode"];
            detail?: string;
            errors?: components["schemas"]["FieldError"][];
        };
        Credentials: {
            email: string;
            /** Format: password */
            password: string;
        };
        Owner: {
            /** Format: uuid */
            id: string;
            email: string;
        };
        ListCreate: {
            title: string;
            occasion?: string;
            /** Format: date */
            event_date?: string;
            greeting?: string;
        };
        ListUpdate: {
            title?: string;
            occasion?: string;
            /** @description A date `YYYY-MM-DD`, or an empty string to clear it. */
            event_date?: string;
            greeting?: string;
            reserve_open?: boolean;
            archived?: boolean;
        };
        List: {
            /** Format: uuid */
            id: string;
            title: string;
            occasion: string;
            /** Format: date */
            event_date: string | null;
            greeting: string;
            /** @description The token in the share link. `null` while sharing is off. */
            share_token: string | null;
            reserve_open: boolean;
            archived: boolean;
            wish_count: number;
            /** Format: date-time */
            created_at: string;
            /** Format: date-time */
            updated_at: string;
        };
        ListPage: {
            items: components["schemas"]["List"][];
        };
        ListDetail: {
            list: components["schemas"]["List"];
            wishes: components["schemas"]["Wish"][];
        };
        WishCreate: {
            title: string;
            description?: string;
            url?: string;
            shop?: string;
            /** Format: int64 */
            price_cents?: number;
            /** @default EUR */
            currency: string;
            /** @default 1 */
            priority: number;
            /** @default 1 */
            quantity: number;
        };
        WishUpdate: {
            title?: string;
            description?: string;
            url?: string;
            shop?: string;
            /** Format: int64 */
            price_cents?: number;
            clear_price?: boolean;
            currency?: string;
            priority?: number;
            quantity?: number;
            archived?: boolean;
        };
        Wish: {
            /** Format: uuid */
            id: string;
            /** Format: uuid */
            list_id: string;
            title: string;
            description: string;
            url: string;
            shop: string;
            /** Format: int64 */
            price_cents: number | null;
            currency: string;
            priority: number;
            quantity: number;
            position: number;
            archived: boolean;
            /** @description Whether the wish has a picture. The object key is never sent. */
            has_picture: boolean;
            /** Format: date-time */
            created_at: string;
            /** Format: date-time */
            updated_at: string;
        };
        SharedList: {
            title: string;
            occasion: string;
            /** Format: date */
            event_date: string | null;
            greeting: string;
            reserve_open: boolean;
            wishes: components["schemas"]["SharedWish"][];
        };
        SharedWish: {
            /** Format: uuid */
            id: string;
            title: string;
            description: string;
            url: string;
            shop: string;
            /** Format: int64 */
            price_cents: number | null;
            currency: string;
            priority: number;
            quantity: number;
            /** @description How many pieces nobody has taken. */
            available: number;
            /** @description Whether the wish has a picture. It is the same for a taken and a free wish. */
            has_picture: boolean;
            /** @description The reservation of the viewer, or `null`. */
            mine: components["schemas"]["SharedMine"] | null;
            /**
             * Format: int64
             * @description The sum of the pledges of all guests, in the currency of the wish.
             */
            pledged_cents: number;
            /** @description The pledges of all guests, oldest first. Empty when there are none. */
            pledges: components["schemas"]["SharedPledge"][];
        };
        SharedPledge: {
            /** @description The name the guest gave, or an empty text. */
            name: string;
            /** Format: int64 */
            amount_cents: number;
            /** @description Whether the viewer made this pledge. */
            mine: boolean;
        };
        SharedMine: {
            quantity: number;
            state: components["schemas"]["ReservationState"];
            name: string;
        };
        /** @enum {string} */
        ReservationState: "reserved" | "bought";
        PledgeInput: {
            /** Format: int64 */
            amount_cents: number;
            name?: string;
        };
        ReservationInput: {
            /** @default 1 */
            quantity: number;
            state?: components["schemas"]["ReservationState"];
            name?: string;
        };
    };
    responses: {
        /** @description The picture. The type is one of `image/jpeg`, `image/png`, `image/gif` and `image/webp`. */
        Picture: {
            headers: {
                /** @description A tag derived from the object key. It changes when the picture is replaced. */
                ETag?: string;
                /** @description Always `private, no-cache`, so a client asks again. */
                "Cache-Control"?: string;
                [name: string]: unknown;
            };
            content: {
                "image/*": string;
            };
        };
        /** @description The picture is the one the client holds. */
        PictureNotModified: {
            headers: {
                ETag?: string;
                "Cache-Control"?: string;
                [name: string]: unknown;
            };
            content?: never;
        };
        /** @description An error. The `code` is stable. */
        Problem: {
            headers: {
                [name: string]: unknown;
            };
            content: {
                /**
                 * @example {
                 *       "type": "about:blank",
                 *       "title": "The resource does not exist",
                 *       "status": 404,
                 *       "code": "not_found"
                 *     }
                 */
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
    };
    parameters: {
        ListId: string;
        WishId: string;
        /** @description The share token of a list. */
        ShareToken: string;
        /** @description The `ETag` of a picture the client holds. */
        IfNoneMatch: string;
    };
    requestBodies: never;
    headers: never;
    pathItems: never;
}
export type $defs = Record<string, never>;
export interface operations {
    signup: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** @description The email address and the password of the new account. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "email": "ada@example.com",
                 *       "password": "correct horse battery"
                 *     }
                 */
                "application/json": components["schemas"]["Credentials"];
            };
        };
        responses: {
            /** @description The new owner. The cookies of the session are set. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Owner"];
                };
            };
            400: components["responses"]["Problem"];
            409: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
        };
    };
    login: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** @description The email address and the password of the account. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "email": "ada@example.com",
                 *       "password": "correct horse battery"
                 *     }
                 */
                "application/json": components["schemas"]["Credentials"];
            };
        };
        responses: {
            /** @description The owner. The cookies of the session are set. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Owner"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
        };
    };
    logout: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The session is over. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
        };
    };
    getMe: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The owner. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Owner"];
                };
            };
            401: components["responses"]["Problem"];
        };
    };
    listLists: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The lists. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ListPage"];
                };
            };
            401: components["responses"]["Problem"];
        };
    };
    createList: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** @description The fields of the new list. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "title": "Birthday",
                 *       "occasion": "30th birthday",
                 *       "event_date": "2027-03-14"
                 *     }
                 */
                "application/json": components["schemas"]["ListCreate"];
            };
        };
        responses: {
            /** @description The new list. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["List"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
        };
    };
    getList: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                list_id: components["parameters"]["ListId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The list and its wishes. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ListDetail"];
                };
            };
            401: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    deleteList: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                list_id: components["parameters"]["ListId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The list is gone. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    updateList: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                list_id: components["parameters"]["ListId"];
            };
            cookie?: never;
        };
        /** @description The fields to change. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "reserve_open": false
                 *     }
                 */
                "application/json": components["schemas"]["ListUpdate"];
            };
        };
        responses: {
            /** @description The changed list. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["List"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    shareList: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                list_id: components["parameters"]["ListId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The list with its new share token. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["List"];
                };
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    unshareList: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                list_id: components["parameters"]["ListId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The list without a share token. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["List"];
                };
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    createWish: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                list_id: components["parameters"]["ListId"];
            };
            cookie?: never;
        };
        /** @description The fields of the new wish. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "title": "Headphones",
                 *       "price_cents": 12900,
                 *       "quantity": 1
                 *     }
                 */
                "application/json": components["schemas"]["WishCreate"];
            };
        };
        responses: {
            /** @description The new wish. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Wish"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    getWish: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The wish. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Wish"];
                };
            };
            401: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    deleteWish: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The wish is gone. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    updateWish: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        /** @description The fields to change. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "title": "Better headphones"
                 *     }
                 */
                "application/json": components["schemas"]["WishUpdate"];
            };
        };
        responses: {
            /** @description The changed wish. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Wish"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    getWishPicture: {
        parameters: {
            query?: never;
            header?: {
                /** @description The `ETag` of a picture the client holds. */
                "If-None-Match"?: components["parameters"]["IfNoneMatch"];
            };
            path: {
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: components["responses"]["Picture"];
            304: components["responses"]["PictureNotModified"];
            401: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            503: components["responses"]["Problem"];
        };
    };
    setWishPicture: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        /** @description The picture, at most 5 MiB. */
        requestBody: {
            content: {
                "application/octet-stream": string;
            };
        };
        responses: {
            /** @description The wish with its new picture. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Wish"];
                };
            };
            /** @description The file is no accepted picture. The field `picture` says why. `required` is an empty body, `unsupported_type` a type that is not accepted, `invalid_format` a file that cannot be read, `out_of_range` a side over 6000 pixels or more than 24,000,000 pixels in all. A body over 5 MiB answers `413` instead. */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["Problem"];
                };
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            413: components["responses"]["Problem"];
            503: components["responses"]["Problem"];
        };
    };
    deleteWishPicture: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The wish without a picture. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Wish"];
                };
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            503: components["responses"]["Problem"];
        };
    };
    getSharedList: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The shared list. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedList"];
                };
            };
            404: components["responses"]["Problem"];
        };
    };
    reserveWish: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        /** @description How many pieces to take and in which state, with an optional name. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "quantity": 1,
                 *       "state": "reserved",
                 *       "name": "Grandma"
                 *     }
                 */
                "application/json": components["schemas"]["ReservationInput"];
            };
        };
        responses: {
            /** @description The wish as the guest sees it now. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedWish"];
                };
            };
            400: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            409: components["responses"]["Problem"];
        };
    };
    releaseWish: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The wish as the guest sees it now. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedWish"];
                };
            };
            404: components["responses"]["Problem"];
        };
    };
    getSharedWishPicture: {
        parameters: {
            query?: never;
            header?: {
                /** @description The `ETag` of a picture the client holds. */
                "If-None-Match"?: components["parameters"]["IfNoneMatch"];
            };
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: components["responses"]["Picture"];
            304: components["responses"]["PictureNotModified"];
            404: components["responses"]["Problem"];
            503: components["responses"]["Problem"];
        };
    };
    pledgeWish: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        /** @description The amount in whole cents, with an optional name that other guests see. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "amount_cents": 2000,
                 *       "name": "Anna"
                 *     }
                 */
                "application/json": components["schemas"]["PledgeInput"];
            };
        };
        responses: {
            /** @description The wish as the guest sees it now. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedWish"];
                };
            };
            400: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            409: components["responses"]["Problem"];
        };
    };
    withdrawPledge: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The wish as the guest sees it now. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedWish"];
                };
            };
            404: components["responses"]["Problem"];
        };
    };
}
