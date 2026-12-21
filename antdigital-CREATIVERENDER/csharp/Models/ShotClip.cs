// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.CREATIVERENDER.Models
{
    // 镜头引用的素材切片
    public class ShotClip : TeaModel {
        [NameInMap("clip_id")]
        [Validation(Required=false)]
        public string ClipId { get; set; }

        [NameInMap("frame_url")]
        [Validation(Required=false)]
        public string FrameUrl { get; set; }

    }

}
