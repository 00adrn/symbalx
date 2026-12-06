export class navButton {
    text: string = '';
    redirect: string = '';
    image: any;
}

export class imageItem {
    url: string = '';
    height: number = 0;
    width: number = 0;

    constructor (data?: any) {
        if (!data) return;

        this.url = data.url;
        this.height = data.height;
        this.width = data.width;
    }
}

class spotifyItem {
    id: string = '';
    name: string = '';
    uri: string = '';

    constructor (data?: any) {
        if (!data) return;

        this.id = data.id
        this.name = data.name
        this.uri = data.uri
    }
}

export class artistItem extends spotifyItem {
    images: imageItem[] = [];
    timesListened: number = 0;

    constructor (data?: any) {
        super(data)
        if (!data) return;

        this.images = (data.images ?? []).map((image: any) => new imageItem(image));
        this.timesListened = data.timesListened ?? data.count ?? 0;
    }

    get getImage(): string {
        return this.images[0]?.url ?? '';
    }
}

export class albumItem extends spotifyItem{
    total_tracks: number = 0;
    artists: artistItem[] = [];
    images: imageItem[] = [];
    timesListened: number = 0;

    constructor (data?: any) {
        super(data);
        if (!data) return;

        this.total_tracks = data.total_tracks;
        this.artists = (data.artists ?? []).map((artist: any) => new artistItem(artist));
        this.images = (data.images ?? []).map((image: any) => new imageItem(image))
        this.timesListened = data.timesListened ?? data.count ?? 0;
    }

    get getImage(): string { 
        return this.images.length === 0 ? '' : this.images[0].url; 
    }

    get getArtistString(): string {
        return this.artists.map((artist) => artist.name).filter(Boolean).join(', ');
    }
}

export class trackItem extends spotifyItem {
    album: albumItem = new albumItem();
    artists: artistItem[] = [];
    images: imageItem[] = [];
    timesListened: number = 0;

    constructor (data?: any, timesListened?: number) {
        super(data);
        if (!data) return;

        this.album = new albumItem(data.album);
        this.artists = (data.artists ?? []).map((artist: any) => new artistItem(artist));
        this.images = (data.album?.images ?? []).map((image: any) => new imageItem(image));

        this.timesListened = timesListened ?? data.timesListened ?? data.count ?? 0;
    }

    get getImage(): string { 
        return this.album.getImage; 
    }

    get getArtistString(): string {
        let str = "";
        
        this.artists.map((artist, index) => {
            str += artist.name;

            if (index != this.artists.length - 1) {
                str += ", ";
            }
        });

        return str;
    }
}

export class spotifyUserItem extends spotifyItem {
    display_name: string = '';
    images: imageItem[] = [];

    constructor (data: any) {
        super(data);
        
        this.display_name = data.display_name;
        this.images = (data.images ?? []).map((image: any) => new imageItem(image))
    }

    get getImage(): string {
        return this.images.length === 0 ? '' : this.images[0].url;
    }
}

export class dataItem {
    key: any = "";
    value: any = "";

    constructor(key: any, value: any) {
        this.key = key
        this.value = value
    }
}
