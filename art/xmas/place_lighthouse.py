from deco import *
ISLAND='lighthouse'
def spiral():
    b=''
    for i in range(5):
        y=-280+i*38; h=34+(y+300)*.1
        b+=lights([(-h,y),(h+3,y+27)],5,17,i*2)
    return b
def tower(*b):
    """follows the lighthouse in light-cells.tsx: it was x=0 y=-90 s=.98, now y=-84 s=.93"""
    return '<g transform="translate(0 -84) scale(0.949) translate(0 90)">'+''.join(b)+'</g>'
PLACES={
 'base':[tower(glow('lamp-glow',0,-180,128,.6),spiral(),gable(0,-367,36,36,.75),wreath(0,-122,13)),mound(-113,-124,44,10),mound(119,-114,34,9),gifts(-72,-86,.55),tree(172,-74,.7)],
 'top':[gable(0,-292,66,62,.5),lights([(-197,-199),(-129,-199),(-61,-199)],7,20),lights([(64,-199),(130,-199),(196,-199)],7,20,2),wreath(0,-120,16)],
 'observatory':[p('M-84 -247C-68 -270 -36 -284 0 -284C36 -284 68 -270 84 -247Q68 -244 56 -251Q44 -235 26 -247Q10 -232 -8 -247Q-24 -234 -40 -249Q-58 -238 -66 -252Q-76 -244 -84 -247Z',SNOW),
    lights([(-118,-164),(-59,-164),(0,-164),(59,-164),(120,-164)],6,20),wreath(0,-102,12),gifts(98,-90,.6)],
 'pier':[boardsnow(),lights([(-190,-46),(-124,-46),(-58,-46),(10,-46),(74,-46)],7,22)],
 'shells':[mound(113,-236,30,9),mound(175,-205,44,10),tree(-176,-20,.75)],
 'meadow':[mound(8,-199,30,9),snow(-134,-32,-178,6,3),gifts(-174,-88,.65)],
 'tidepool':[mound(-158,-190,52,11),mound(-20,-208,36,10),mound(155,-193,44,11),mound(193,-154,28,8)],
 'campfire':[gifts(-174,-26,.7),tree(172,-22,.8),snowman(-182,-150,.6,'#2f9e74')],
 'hammock':[lights([(-115,-211),(-49,-204),(17,-200),(83,-204),(135,-211)],9,22)],
 'farbench':[mound(-173,-213,52,11),mound(165,-216,44,11),mound(124,-204,28,8),tree(182,-24,.8),snowman(-184,-24,.75)],
}
