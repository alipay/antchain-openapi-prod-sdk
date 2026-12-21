// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.CREATIVERENDER.Models
{
    // 素材解析汇总
    public class MediaReport : TeaModel {
        [NameInMap("image_count")]
        [Validation(Required=false)]
        public long? ImageCount { get; set; }

        [NameInMap("video_count")]
        [Validation(Required=false)]
        public long? VideoCount { get; set; }

        [NameInMap("audio_count")]
        [Validation(Required=false)]
        public long? AudioCount { get; set; }

        [NameInMap("items")]
        [Validation(Required=false)]
        public List<MediaItem> Items { get; set; }

    }

}
